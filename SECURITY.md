# Security

## Reporting a vulnerability

Report it privately, not in a public issue: open the repository's [Security tab](https://github.com/smidjaworks/smidja-explorer/security) and press **Report a vulnerability**. Only you and the maintainers see the report.

If the button is not there, open an [issue](https://github.com/smidjaworks/smidja-explorer/issues/new) that says only that you have a security report, with no details, and a private way to send it will be arranged.

Say what an attacker could do, the steps to repeat it, and the version or the commit you built from. Do not attach pictures, a library or a log you would not want others to see; a log holds the names of files and folders.

The project is kept up in spare time, so there is no promised time for an answer and no bounty. Please keep the details private until a fix is out.

## Versions that get fixes

There is no release yet; fixes go into `main`. Once there are releases, only the newest one gets fixes.

## What counts

The app runs as you, on your computer, over your own files. These are vulnerabilities:

- A picture, video, sidecar file or project file that runs code, or makes the app read or write where it should not, when the app opens or indexes it.
- A web page, another user of the computer or another computer that reaches the app, its named pipe or the servers it starts on this computer.
- An update, a model, an extension's package or a marketplace source's document that is accepted though its signature or checksum is wrong.
- An assistant (MCP) that gets past its access level, its switched-off tools or the never-send rules.
- An extension that gets more from the app than the permissions you gave it, or an extension's own view that gets out of its frame or reaches the internet.
- A file changed or deleted without you asking, or anything about your files sent to the internet by the app itself.

These are known and by design:

- **An extension is a program that runs as you**, with no sandbox. Its permissions limit what the app gives it, not what the program can do by itself. Add only the ones you trust ([ADR 0072](docs/adr/0072-extensions-hooks-and-blocks.md)).
- **`smidja`, the command line, sees the whole library**, the never-send files included. It is your own tool, and only your Windows account can reach the app through it ([ADR 0028](docs/adr/0028-command-line-and-mcp-server.md)).
- **A program already running under your account** can read the data folder, which is not encrypted.
- **The installer has no Windows certificate**, so SmartScreen warns about it. The app's own updates are checked against a signed list of checksums ([ADR 0058](docs/adr/0058-release-installer-updates-and-languages.md)).

A fault in a library the app is built on (libvips, ONNX Runtime, SQLite, WebView2) or in ffmpeg is best reported to that project; report it here too when the app makes it worse or ships an old version. What it ships is in [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).
