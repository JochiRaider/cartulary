// The message a harness fork sends its pool after its file ran: the modules
// Vite's module runner evaluated for the file (G115, G128). Vitest's own
// messages never carry this tag, and the pool keeps it from Vitest.
export const modulesMessage = "__cartulary_file_modules__";
