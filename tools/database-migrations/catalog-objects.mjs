import { catalogDDLSource } from "./catalog-ddl-source.mjs";

const identifier = "[A-Za-z_][A-Za-z0-9_]*";
// Every reference names its schema. Only CREATE INDEX cannot: PostgreSQL puts
// an index in the schema of its table and accepts no other name there.
const relation = `(${identifier}\\.${identifier})`;
const pattern = (source) => new RegExp(`^${source}`, "iu");
const createTable = pattern(`CREATE\\s+TABLE\\s+${relation}`);
const alterTable = pattern(`ALTER\\s+TABLE\\s+(?:ONLY\\s+)?${relation}`);
const createIndex = pattern(`CREATE\\s+(?:UNIQUE\\s+)?INDEX\\s+(${identifier})\\s+ON\\s+(?:ONLY\\s+)?${relation}`);
const createTrigger = pattern(`CREATE\\s+(CONSTRAINT\\s+)?TRIGGER\\s+(${identifier})\\s[\\s\\S]*?\\sON\\s+${relation}\\s[\\s\\S]*?\\sEXECUTE\\s+FUNCTION\\s+${relation}\\s*\\(`);
const createStandalone = pattern(`CREATE\\s+(VIEW|SEQUENCE|FUNCTION)\\s+${relation}`);
const dropTrigger = pattern(`DROP\\s+TRIGGER\\s+(${identifier})\\s+ON\\s+${relation}\\s*$`);
const dropFunction = pattern(`DROP\\s+FUNCTION\\s+${relation}\\s*\\([^()]*\\)\\s*$`);
const dropObject = pattern(`DROP\\s+(TABLE|VIEW|SEQUENCE|INDEX)\\s+${relation}\\s*$`);
// The changes to a table that this projection can read.
const tableAction = new RegExp(`^(?:(?:ADD|DROP)\\s+(?:COLUMN|CONSTRAINT)\\s|VALIDATE\\s+CONSTRAINT\\s|RENAME\\s+COLUMN\\s|ALTER\\s+COLUMN\\s+${identifier}\\s+(?:TYPE|SET|DROP)\\s|(?:ENABLE|DISABLE)\\s+(?:(?:ALWAYS|REPLICA)\\s+)?TRIGGER\\s)`, "iu");
// PostgreSQL's grammar has no other way for a table statement to create a
// constraint, and therefore an index, or a sequence. LIKE copies both.
const namedConstraint = new RegExp(`\\bCONSTRAINT\\s+${identifier}\\s+(?:FOREIGN\\s+KEY\\s*\\(\\s*\\)\\s*REFERENCES|PRIMARY\\s+KEY|UNIQUE|CHECK|REFERENCES|EXCLUDE|NOT\\s+NULL)\\b`, "giu");
const unnamedObject = /\b(?:(?:FOREIGN|PRIMARY)\s+KEY|UNIQUE|CHECK|REFERENCES|LIKE|EXCLUDE\s+USING|AS\s+IDENTITY)\b|\bEXCLUDE\s*\(/iu;
const serialColumn = new RegExp(`^(?:ADD\\s+COLUMN\\s+)?${identifier}\\s+(?:(?:SMALL|BIG)?SERIAL|SERIAL[248])\\b`, "iu");
const renamed = /^ALTER\s+(?:TABLE\s+(?:ONLY\s+)?\S+\s+RENAME\s+(?!COLUMN\b)|(?!TABLE\b)[\s\S]*\sRENAME\s)/iu;

// Projects authored Up DDL onto the objects that exist at the catalog head, in
// a map keyed `kind:qualified name`. Each statement is read by itself: a
// constraint belongs to the table its own statement names, and the cost grows
// with the text. A declaration this subset cannot read fails, and so does one
// that leaves PostgreSQL to name an object, so none is left out silently.
// PostgreSQL's own catalog is the independent witness.
export function collectCatalogObjects(migrations) {
  const objects = new Map();
  for (const { version, filename, source } of migrations) {
    const up = source.split(/^-- \+goose Down\s*$/mu, 1)[0];
    for (const text of catalogDDLSource(up).split(";")) {
      applyStatement(objects, text.trim(), { version, filename });
    }
  }
  return objects;
}

function applyStatement(objects, statement, allocation) {
  const fail = (detail) => { throw new Error(`${allocation.filename}: ${detail}`); };
  const add = (kind, name, object = {}) => {
    const key = `${kind}:${name}`;
    // One name with two signatures is one identity in the manifest.
    if (objects.has(key)) fail(`${key} is declared twice`);
    objects.set(key, { kind, name, dependencies: [], ...allocation, ...object });
    return key;
  };
  const remove = (key) => {
    if (!objects.has(key)) fail(`${key} is dropped but does not exist`);
    const removed = new Set([key]);
    // A set grows while it is walked, so this reaches dependents of dependents.
    for (const gone of removed) {
      for (const [candidate, object] of objects) if (object.dependencies.includes(gone)) removed.add(candidate);
    }
    for (const gone of removed) objects.delete(gone);
  };

  let match;
  if ((match = createTable.exec(statement))) {
    const table = add("table", match[1]);
    const body = statement.slice(match[0].length).trim();
    if (topLevelItems(body).join() !== "()") fail(`unsupported declaration: ${statement.slice(0, 80)}`);
    requireNamedObjects(topLevelItems(body.slice(1, -1)), fail);
    applyConstraints(statement, table, { add, remove, fail });
  } else if (renamed.test(statement)) {
    fail(`unsupported rename: ${statement.slice(0, 80)}`);
  } else if ((match = alterTable.exec(statement))) {
    const actions = topLevelItems(statement.slice(match[0].length));
    for (const action of actions) if (!tableAction.test(`${action} `)) fail(`unsupported table change: ${action.slice(0, 80)}`);
    requireNamedObjects(actions, fail);
    applyConstraints(statement, `table:${match[1]}`, { add, remove, fail });
  } else if ((match = createIndex.exec(statement))) {
    const table = `table:${match[2]}`;
    add("index", indexName(table, match[1]), { table, dependencies: [table] });
  } else if ((match = createTrigger.exec(statement))) {
    const table = `table:${match[3]}`;
    const name = `${match[3]}.${match[2]}`;
    const trigger = { table, dependencies: [table], executes: `routine:${match[4]}` };
    add("trigger", name, trigger);
    if (match[1]) add("constraint", name, trigger);
  } else if ((match = createStandalone.exec(statement))) {
    add({ VIEW: "view", SEQUENCE: "sequence", FUNCTION: "routine" }[match[1].toUpperCase()], match[2]);
  } else if ((match = dropTrigger.exec(statement))) {
    const name = `${match[2]}.${match[1]}`;
    remove(`trigger:${name}`);
    if (objects.has(`constraint:${name}`)) remove(`constraint:${name}`);
  } else if ((match = dropFunction.exec(statement))) {
    remove(`routine:${match[1]}`);
  } else if ((match = dropObject.exec(statement))) {
    remove(`${match[1].toLowerCase()}:${match[2]}`);
  } else if (/^(?:CREATE|DROP|ALTER\s+TABLE)\b/iu.test(statement)) {
    fail(`unsupported declaration: ${statement.slice(0, 80)}`);
  }
}

// The comma-separated items of a list, with every inner group reduced to "()".
function topLevelItems(list) {
  const items = [""];
  let depth = 0;
  for (const character of list) {
    if (character === ")") depth--;
    if (depth === 0 && character === ",") items.push("");
    else if (depth === 0) items[items.length - 1] += character;
    if (character === "(") depth++;
  }
  return items.map((item) => item.trim());
}

function requireNamedObjects(items, fail) {
  for (const item of items) {
    if (unnamedObject.test(item.replace(namedConstraint, " ")) || serialColumn.test(item)) {
      fail(`an object without an authored name: ${item.replace(/\s+/gu, " ").slice(0, 80)}`);
    }
  }
}

function applyConstraints(statement, table, { add, remove, fail }) {
  const relationName = table.slice("table:".length);
  const matches = [...statement.matchAll(new RegExp(`\\b(?:(ADD|DROP|VALIDATE|ALTER)\\s+)?CONSTRAINT\\s+(${identifier})`, "giu"))];
  for (const [position, match] of matches.entries()) {
    const action = match[1]?.toUpperCase() ?? "ADD";
    const key = `constraint:${relationName}.${match[2]}`;
    if (action === "DROP") remove(key);
    if (action !== "ADD") continue;
    const definition = statement.slice(match.index + match[0].length, matches[position + 1]?.index);
    const reference = new RegExp(`^\\s+(?:FOREIGN\\s+KEY\\s*\\([^)]+\\)\\s+)?REFERENCES\\s+${relation}`, "iu").exec(definition);
    if (!reference && /^\s+(?:FOREIGN|REFERENCES)\b/iu.test(definition)) fail(`unsupported reference in ${key}`);
    const dependencies = [table, ...(reference ? [`table:${reference[1]}`] : [])];
    add("constraint", `${relationName}.${match[2]}`, { table, dependencies });
    // PostgreSQL gives the backing index the name of its key constraint.
    if (/^\s+(?:PRIMARY\s+KEY|UNIQUE)\b/iu.test(definition)) {
      add("index", indexName(table, match[2]), { table, dependencies: [table, key] });
    }
  }
}

function indexName(table, name) {
  return `${table.slice("table:".length).split(".")[0]}.${name}`;
}
