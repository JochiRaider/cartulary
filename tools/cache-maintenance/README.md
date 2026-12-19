# Linux host cache maintenance

Run from the checkout root. Preview is the default action.

```sh
make -f tools/cache-maintenance/Makefile preview
```

| Cache | Collect at | Trim to |
| --- | ---: | ---: |
| Default machine Go build cache | 128 GiB | 96 GiB |
| Current checkout's harness artifact store | 32 GiB | 24 GiB |

The preview reports allocated Linux filesystem bytes. Each least-recently-used
output is grouped with every action record or producer key referencing it. A
recent reference protects the whole group. Store objects have a minimum
one-hour grace period. Unknown contents count toward usage and can prevent a
cache from reaching its target. Unexpected links or malformed ownership records
stop the pass.

The operator resolves the shared Go build cache under the user's cache home
and the artifact store from the checkout's workspace layout. The compiler for
the operator uses a temporary build cache. The module cache must already hold
the pinned toolchain and dependencies. Test fixtures run with
`make -f tools/cache-maintenance/Makefile check`.

## Applying a plan

After authorizing removal, run `make -f tools/cache-maintenance/Makefile apply`.
Apply recomputes both plans under exclusive admission and reports the measured
space released. An interrupted collection resumes toward the low watermark on
the next apply, including after usage has fallen below the trigger.

The operator takes the workspace locks for this repository's registered
worktrees and the existing Go cache directory lock across checkouts. Run an
apply while unmanaged clients of this cache and independent older clones are
stopped. Keep them idle for its duration. Updated managed clients take shared
admission. Ordinary builds retain their existing bounded age-based collection.

## Periodic operation

The `systemd/` directory contains optional user service and timer templates.
Use the timer on machines where all clients of the shared cache participate in
admission. Install the two templates in the user's systemd unit directory,
reload the user manager, and enable the timer instance whose instance name is
the escaped absolute checkout path (`systemd-escape --path`). The timer checks
after user-manager startup and hourly thereafter. A busy invocation exits
before collection and the timer tries again on its next tick. Installing the
source files in a checkout does not activate the timer.
