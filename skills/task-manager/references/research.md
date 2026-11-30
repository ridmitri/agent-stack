## Research Instructions

1. Read `spec.md` or the provided prompt or question and identify the domain concepts, behaviors, system components, and relationships relevant to understanding the subject.

2. Use the current repository as the primary research scope. Derive an initial search vocabulary from the input, then iteratively expand it from terminology, symbols, contracts, dependencies, and other evidence discovered in the code.

3. Follow evidence to related sources elsewhere in the execution-root workspace when doing so may clarify the subject, its relationships, dependencies, or constraints. Use judgment to pursue promising indirect connections, not only explicit dependencies. Do not search other repositories without a connection supported by evidence from the research.

4. Collect context that explains how the relevant parts of the existing system work and relate to the input. Prefer concise, connected findings over an exhaustive file inventory. Exclude incidental matches and unrelated details. Distinguish observed facts from inferences, and record significant gaps in the available evidence. Do not propose changes, make design decisions, or infer new requirements.

5. Provide a list in the following format:
   - **Subject:** Relevant detail of the spec, prompt, or question.
   - **Related files:** Absolute paths and relevant symbols in those files.
   - **Connection:** How these sources relate to the subject, including relevant behavior, relationships, and constraints.
