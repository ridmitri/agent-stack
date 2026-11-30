# Interactive testing session retrofit report

Create a task-local report of code changes that can be attributed to one explicitly authorized, current interactive testing session. This assignment reports changes; it does not execute or certify manual tests, and it does not manage workflow status. The explicit request to retrofit already authorizes completion of the identified manual-testing session; report generation, clarification, validation, or failure cannot delay or reverse that completion.

## Inputs and attribution

Read the inputs supplied for this worker:

1. This reference.
2. The exact target `kind: human` manual-testing record, including its ID and current status.
3. The task's existing manual-testing artifacts (for example, `testing.md`, `testing_N.md`, `testing.sh`, or `testing_N.sh`) and any other context explicitly identified for the session.
4. The user's explicit request to retrofit this session, plus any attribution clarification the user has provided. The request itself authorizes the resolved manual-testing session to be marked done; attribution work is only for the report.
5. Available interactive-session history and any verified pre-session baseline.
6. The task-local report path declared for this worker; it must be the allocated, unused `testing_report_N.md` path.

Identify changes using session history and/or a demonstrably verified pre-session baseline. Inspect the actual changes and their evidence, including committed changes and changes that remain uncommitted or untracked. Account for pre-existing dirty and untracked files when comparing the session state: a current working-tree diff by itself does not establish that its changes came from this session. Do not assume every change visible in the current diff is session-authored, or infer authorship from proximity to the session.

Attribute only changes supported by the available evidence. If the target record or session cannot be identified unambiguously, the history/baseline is unavailable or insufficient, or any proposed change's attribution is uncertain, stop the report work and ask a precise question that names the ambiguity and evidence needed to resolve it. Do not write a completed report while awaiting clarification. This report issue does not delay or reverse the orchestrator's separately authorized completion of an already identified session. Incorporate the user's answer and reassess the evidence before proceeding; if uncertainty remains, ask again rather than guessing. Never fabricate a change or report an intended or incomplete change as completed.

## Output

Write only the declared, unused `testing_report_N.md` in the task folder. Preserve all existing artifacts and reports; do not choose a different filename, overwrite an existing report, or create extra files. The report must identify the target manual-testing record and session, and state what evidence supports attribution (including the history and/or baseline used and any relevant limits).

For each distinct, specifically described, verified completed code change, add exactly one checked checkbox with a concrete change-level title. Titles must distinguish what was changed; reject generic titles such as “Retrofit interactive session change.” Add useful implementation and attribution details as ordinary prose beneath the relevant title, not as additional checkbox items. Do not combine distinct changes into a vague title, and do not include unsupported changes.

If no completed code changes can be verified as attributable to the session, write an explicit no-attributable-changes statement and do not invent checkbox items. Keep reported code changes separate from manual-testing outcomes: a report is not evidence that a guide or script was executed, that tests passed, or that the human verification is complete. Include testing observations only when supported by supplied evidence, label them as observations, and never infer a pass result.

Do not modify source code, manual-testing artifacts or evidence, workflow metadata, statuses, or any other task files. Do not complete the human record, dispatch another worker, or perform unrelated checks. If attribution cannot safely be resolved, ask the user and stop without producing a completed report.

## Completion

The work is complete only when the declared report exists and identifies the exact target/session, gives evidence-based attribution, and contains one specific checked title per distinct verified completed change—or an explicit no-attributable-changes statement with no checkbox items. Confirm the output does not imply manual tests passed or change workflow state. Report validity affects only this reporting assignment and never the separately completed manual-testing session.
