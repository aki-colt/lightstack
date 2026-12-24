## 1. Static checks

- [x] 1.1 Cover package versions, contributions, paths, permissions and incomplete modules in failing tests.
- [x] 1.2 Reuse package parsers and validate Wasm without execution.
- [x] 1.3 Document supported files, diagnostics and the limits of static checking.

## 2. CLI verification

- [x] 2.1 Verify the standalone command in a disposable Windows directory without credentials or service configuration.
- [x] 2.2 Check exit status, rejected inputs and the absence of filesystem side effects.
- [x] 2.3 Verify that the Windows executable rejects NTFS directory junctions at the package root and in a contribution slot.
- [ ] 2.4 Repeat the symbolic link rejection test in an environment that can create links. Windows skipped this case for lack of privilege.
