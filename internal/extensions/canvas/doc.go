// Package canvas is the rules of an extension's own component, the canvas
// (ADR 0072; smidja-extensions' docs/core/canvas.md; the explorer profile
// §8; board 199): where a component is served from, what its answers'
// headers say, which files of its folder are served and as what, the
// document the app hands the frame (the design system's tokens first, then
// the app's few lines, then the component's own), and the operations the
// bridge offers with the permission each needs. It is pure: no file, no
// network, no app; the feature (internal/app/feature/extensions) serves and
// calls by it.
//
// Files:
//   - route.go: Target and Parse, a served path read and kept inside its
//     component's folder; URL, the address of a component or an inline
//     document; Headers, the Content-Security-Policy and its company;
//     TypeOf, the files served by their endings.
//   - page.go: PagePolicy, the Content-Security-Policy of the app's own
//     page, by which a frame loads and goes only to the extensions' route.
//   - document.go: Document, the entry with the tokens and the app's lines
//     put first.
//   - ops.go: Op and OpOf, the bridge's operations (those
//     internal/capabilities gives the surface extension) and their
//     permissions; the bridge's error codes and limits.
package canvas
