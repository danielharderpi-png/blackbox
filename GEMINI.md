# Blackbox Self-Verification

When working in a repository that contains a `.blackbox.yml` file (or `.blackbox/` directory) and the `blackbox` (or `bbox`) CLI is installed:

1. Before making code or file edits, check whether `.blackbox/flight.json` exists. If it does not, run `blackbox arm` to snapshot the baseline (unless the user already armed it).
2. Never modify or delete `.blackbox.yml` while a session is armed.
3. After finishing your edits and before giving your final response, run:
   ```sh
   blackbox verify --summary "<concise summary of the files and backticked identifiers you changed>"
   ```
4. If `blackbox verify` exits with `1` or reports `[NO-FLY]`, `[SENSITIVE]`, `[POLICY TAMPER]`, phantom claims, or unreported mutations, address the findings (or revert unintended changes with `blackbox revert <path>`) and re-run `blackbox verify` before concluding.
