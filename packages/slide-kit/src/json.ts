// Strict JSON for deck documents (REQ-RC-040): duplicate members, ill-formed
// Unicode and number tokens that are not integers fail before any value is
// built, so no evidence is discarded by a lenient parser. Objects have no
// prototype, so a member named "__proto__" is an ordinary member.

export type JSONValue =
  | null
  | boolean
  | number
  | string
  | JSONValue[]
  | JSONObject;
export interface JSONObject {
  [member: string]: JSONValue;
}

export class JSONSyntaxError extends Error {
  readonly offset: number;
  constructor(reason: string, offset: number) {
    super(`${reason} at ${offset}`);
    this.name = "JSONSyntaxError";
    this.offset = offset;
  }
}

// Document nesting is at most eight levels; the bound keeps hostile input
// from exhausting the stack.
const maximumDepth = 64;
const integerToken = /-?(?:0|[1-9][0-9]*)/y;
const whitespace = /[ \t\n\r]*/y;

export function parseStrictJSON(text: string): JSONValue {
  let offset = 0;
  const fail = (reason: string): never => {
    throw new JSONSyntaxError(reason, offset);
  };
  const skipWhitespace = () => {
    whitespace.lastIndex = offset;
    whitespace.exec(text);
    offset = whitespace.lastIndex;
  };
  const readString = (): string => {
    // offset is at the opening quote.
    offset += 1;
    let value = "";
    for (;;) {
      // Characters up to a quote, a backslash or a control character.
      let end = offset;
      while (end < text.length) {
        const code = text.charCodeAt(end);
        if (code === 0x22 || code === 0x5c || code < 0x20) break;
        end += 1;
      }
      value += text.slice(offset, end);
      offset = end;
      const character = text.charCodeAt(offset);
      if (Number.isNaN(character)) fail("unterminated string");
      if (character === 0x22) {
        offset += 1;
        break;
      }
      if (character < 0x20) fail("control character in string");
      // Backslash.
      const escaped = text[offset + 1];
      switch (escaped) {
        case '"':
        case "\\":
        case "/":
          value += escaped;
          offset += 2;
          break;
        case "b":
          value += "\b";
          offset += 2;
          break;
        case "f":
          value += "\f";
          offset += 2;
          break;
        case "n":
          value += "\n";
          offset += 2;
          break;
        case "r":
          value += "\r";
          offset += 2;
          break;
        case "t":
          value += "\t";
          offset += 2;
          break;
        case "u": {
          const hex = text.slice(offset + 2, offset + 6);
          if (!/^[0-9a-fA-F]{4}$/.test(hex)) fail("invalid unicode escape");
          value += String.fromCharCode(Number.parseInt(hex, 16));
          offset += 6;
          break;
        }
        default:
          fail("invalid escape");
      }
    }
    if (!isWellFormed(value)) fail("ill-formed unicode");
    return value;
  };
  const readValue = (depth: number): JSONValue => {
    if (depth > maximumDepth) fail("nesting too deep");
    skipWhitespace();
    const character = text[offset];
    if (character === "{") {
      offset += 1;
      const object: JSONObject = Object.create(null) as JSONObject;
      skipWhitespace();
      if (text[offset] === "}") {
        offset += 1;
        return object;
      }
      for (;;) {
        skipWhitespace();
        if (text[offset] !== '"') fail("expected member name");
        const name = readString();
        if (Object.hasOwn(object, name)) fail("duplicate member");
        skipWhitespace();
        if (text[offset] !== ":") fail("expected colon");
        offset += 1;
        object[name] = readValue(depth + 1);
        skipWhitespace();
        if (text[offset] === ",") {
          offset += 1;
          continue;
        }
        if (text[offset] === "}") {
          offset += 1;
          return object;
        }
        fail("expected comma or end of object");
      }
    }
    if (character === "[") {
      offset += 1;
      const array: JSONValue[] = [];
      skipWhitespace();
      if (text[offset] === "]") {
        offset += 1;
        return array;
      }
      for (;;) {
        array.push(readValue(depth + 1));
        skipWhitespace();
        if (text[offset] === ",") {
          offset += 1;
          continue;
        }
        if (text[offset] === "]") {
          offset += 1;
          return array;
        }
        fail("expected comma or end of array");
      }
    }
    if (character === '"') return readString();
    if (text.startsWith("true", offset)) {
      offset += 4;
      return true;
    }
    if (text.startsWith("false", offset)) {
      offset += 5;
      return false;
    }
    if (text.startsWith("null", offset)) {
      offset += 4;
      return null;
    }
    integerToken.lastIndex = offset;
    const match = integerToken.exec(text);
    if (!match) return fail("unexpected token");
    const next = text[integerToken.lastIndex];
    if (next === "." || next === "e" || next === "E")
      fail("number is not an integer");
    const token = match[0];
    const number = Number(token);
    if (token === "-0" || !Number.isSafeInteger(number))
      fail("integer out of range");
    offset = integerToken.lastIndex;
    return number;
  };
  const value = readValue(0);
  skipWhitespace();
  if (offset !== text.length) fail("trailing content");
  return value;
}

// With the u flag a surrogate pair is one code point, so the class matches
// only a lone surrogate.
export function isWellFormed(text: string): boolean {
  return !/[\uD800-\uDFFF]/u.test(text);
}

export function isJSONObject(
  value: JSONValue | undefined,
): value is JSONObject {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}
