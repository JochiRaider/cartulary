import { isUnappliedRefusal } from "../shared/publicError";
import {
  type BeginProtectedRequest,
  protectedRequest,
} from "./protectedRequest";

const failed = { kind: "failed" } as const;
const refused = { kind: "refused" } as const;

type Failure = {
  readonly ok: false;
  readonly status: number;
  readonly payload: { readonly error: { readonly code: string } };
};

// The text predicate matches whole words of letters and numbers (Core 01
// §3.3.4.1); text without one is no search, which the route would refuse.
export const searchableText = (search: string) => /[\p{L}\p{N}]/u.test(search);

export function catalogDispatcher(begin?: BeginProtectedRequest) {
  // Both operations must observe denial even when the body is unreadable
  // or fails public contract validation. Only a validated incident error
  // distinguishes a concealed incident from other 404 responses.
  return async function dispatch<T>(
    signal: AbortSignal,
    request: (
      observe: (response: Response) => void,
    ) => Promise<{ readonly ok: true; readonly payload: T } | Failure>,
  ) {
    return protectedRequest(signal, begin, "read", async (observer) => {
      const result = await request(observer.onResponse).catch(() => null);
      if (signal.aborted) return failed;
      if (result && !result.ok) observer.onError(result.payload.error.code);
      if (observer.denied) return refused;
      if (
        result &&
        !result.ok &&
        isUnappliedRefusal(result.status, result.payload.error)
      )
        return { kind: "temporary" } as const;
      return result?.ok
        ? ({ kind: "ok", payload: result.payload } as const)
        : failed;
    }).catch(() => failed);
  };
}
