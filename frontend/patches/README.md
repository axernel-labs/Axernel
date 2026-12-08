# Patched dependencies

## `@radix-ui/react-toast@1.2.23`

Every toast mounted itself as a `DismissableLayer.Root`. That layer stack keeps
an Escape listener on the highest layer only, so a toast raised over an open
dialog or drawer detached that surface's own listener: copying inside the run
details drawer and pressing Escape dismissed the toast and left the drawer open,
and a second press was needed to leave. `onEscapeKeyDown` with `preventDefault`
does not help, because by then the dialog has no listener to fall back on.

The patch removes that wrapper from `ToastImpl`. A toast still closes on its own
timer, on its close button, and on Escape while focus is genuinely inside it; it
no longer takes a key meant for the surface underneath.

`components/ui/toast.stories.tsx` holds `EscapeClosesTheDialogBehindIt`, which
opens a dialog, raises a toast over it and presses Escape once. It fails without
this patch.

On upgrading the package: run the story first. If Radix has fixed the layer
behaviour, delete this patch and the `pnpm.patchedDependencies` entry in the root
`package.json`. If it has not, rebuild the patch with `pnpm patch
@radix-ui/react-toast@<version>` and make the same removal.
