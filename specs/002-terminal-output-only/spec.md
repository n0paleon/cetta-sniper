# Feature Specification: Terminal Output Only

**Feature Branch**: `002-terminal-output-only`

**Created**: 2026-06-28

**Status**: Draft

**Input**: User description: "Remove the option to output to JSON or CSV; output directly to the terminal with a progress bar."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Run Scan with Terminal Output Only (Priority: P1)

As a security researcher using CettaSniper, I want the tool to display all results directly in the terminal with a real-time progress bar so that I can monitor scan progress without needing to manage output files.

**Why this priority**: This is the core change the user requested. Eliminating file-based output simplifies the workflow — users no longer need to specify output paths or open files to see results.

**Independent Test**: Can be fully tested by running CettaSniper without the `--output` flag and verifying that a progress bar appears during the scan and results are printed to the terminal.

**Acceptance Scenarios**:

1. **Given** the user runs a scan without any output flags, **When** the scan completes, **Then** a progress bar is displayed during execution and results are printed directly to the terminal
2. **Given** the user runs a scan, **When** the progress bar updates, **Then** it shows completed/total count, percentage, and current request rate in real time
3. **Given** the user runs a scan targeting 50 URLs, **When** each request completes, **Then** the progress bar advances incrementally until 100% is reached

---

### User Story 2 - Remove File Export Flags (Priority: P1)

As a user, I want the `--output` / `-o` flag removed from the CLI so that there is no confusion about output options and the tool's behavior is straightforward.

**Why this priority**: Keeping the flag after removing its functionality would create a broken UX. Removing it entirely makes the interface clean and unambiguous.

**Independent Test**: Can be tested by running CettaSniper with `--output` and verifying that the CLI rejects the unknown flag with a clear error message.

**Acceptance Scenarios**:

1. **Given** the user runs CettaSniper with `--output results.json`, **When** the CLI parses flags, **Then** an error is returned indicating the flag is unknown
2. **Given** the user runs CettaSniper with `-o results.csv`, **When** the CLI parses flags, **Then** an error is returned indicating the flag is unknown
3. **Given** the user runs CettaSniper with `--help`, **When** the help text is displayed, **Then** no `--output` or `-o` flag appears in the usage information

---

### User Story 3 - Terminal Output Formatting (Priority: P2)

As a user, I want the terminal output to include a clear summary after the scan completes so that I can quickly understand the results without opening a file.

**Why this priority**: Without file export, the terminal summary becomes the sole post-scan reference. It must be comprehensive enough to replace what JSON/CSV previously provided.

**Independent Test**: Can be tested by running a scan and verifying that the terminal summary includes total requests, successes, failures, average response time, and duration.

**Acceptance Scenarios**:

1. **Given** a scan completes with 100 requests, **When** the summary is printed, **Then** it displays total sent, successful count, failed count, average response time, and total duration
2. **Given** a scan completes, **When** the summary is printed, **Then** it is formatted clearly with labeled fields and aligned values

---

### User Story 4 - Non-TTY Output (Priority: P3)

As a user piping CettaSniper output to another command or redirecting to a file, I want the progress bar to degrade gracefully into one-line-per-update text so that the output remains useful without a terminal.

**Why this priority**: Users who pipe output (e.g., to `grep` or a log file) should not receive garbled carriage-return sequences. This is an edge case but important for scriptability.

**Independent Test**: Can be tested by piping CettaSniper output to `cat` and verifying that progress updates appear as clean text lines without control characters.

**Acceptance Scenarios**:

1. **Given** stdout is not a terminal (piped), **When** the scan runs, **Then** progress updates are printed as one line per update in the format `[completed/total] percentage rate`
2. **Given** stdout is not a terminal, **When** the scan completes, **Then** the summary is printed on separate lines without progress bar formatting

---

### Edge Cases

- What happens when the scan is interrupted with Ctrl+C? The progress bar must stop cleanly and print whatever summary is available up to the point of interruption.
- What happens when the target returns errors for all requests? The progress bar must still reach 100% and the summary must show all failures.
- What happens when running with very high concurrency (e.g., 100 workers)? The progress bar must not produce visual artifacts from rapid updates — updates should be rate-limited to avoid flickering.
- What happens when the terminal is very narrow (e.g., 40 columns)? The progress bar must still be readable, though it may truncate gracefully.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST remove the `--output` / `-o` CLI flag entirely; the flag MUST NOT appear in help text or be accepted as input
- **FR-002**: System MUST remove JSON export functionality (`ExportJSON`) and the associated code paths
- **FR-003**: System MUST remove CSV export functionality (`ExportCSV`) and the associated code paths
- **FR-004**: System MUST display a real-time progress bar in the terminal during scan execution, showing completion count, percentage, and request rate
- **FR-005**: System MUST print a results summary to the terminal after scan completion, including total requests sent, successes, failures, average response time, and duration
- **FR-006**: System MUST detect whether stdout is a terminal (TTY) and adjust progress output accordingly — graphical bar for TTY, plain text for non-TTY
- **FR-007**: Progress bar updates MUST be rate-limited to prevent visual flickering when request completion rate is very high
- **FR-008**: System MUST handle interrupted scans (Ctrl+C) by printing a partial summary with results up to the point of interruption

### Key Entities

- **Reporter**: The component responsible for all terminal output. It manages the progress bar rendering, handles TTY detection, and prints the final scan summary. After this change, it will no longer handle file export.
- **Progress Bar**: A visual indicator of scan completion status, displayed in-place during the scan. It shows filled/empty characters with percentage and rate information.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: The `--output` flag is completely removed — running with the flag produces an immediate CLI error
- **SC-002**: Scan results are visible in the terminal without any file-based export step
- **SC-003**: The progress bar updates smoothly without visual flickering at concurrency levels up to 50
- **SC-004**: Non-TTY output contains no control characters or carriage-return sequences
- **SC-005**: Interrupted scans (Ctrl+C) still produce a meaningful partial summary in the terminal

## Assumptions

- The existing progress bar implementation (`Reporter.UpdateProgress`) is retained and enhanced, not rewritten from scratch
- The existing terminal summary (`Reporter.PrintSummary`) is retained and serves as the sole post-scan output
- TTY detection logic already exists and is reliable; no new detection mechanism is needed
- The `Reporter` struct's `isTTY` field and `UpdateProgress` method signature remain compatible with the engine's progress callback
- All existing unit tests for JSON and CSV export will be removed along with the code; new tests will cover the enhanced terminal output behavior
