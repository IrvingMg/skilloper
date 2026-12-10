# Skilloper

A self-training platform where developers practise with quizzes, either with immediate feedback or under exam-like conditions.

## Language

### Quizzes

**Quiz**:
An ordered set of **Questions** owned by one user, played in either practice or exam mode.
_Avoid_: Test, exam (as a noun for the set itself)

**Question**:
A prompt with options, of which one or more are correct, plus an explanation of why.

**Draft**:
Unsaved **Quiz** content the user is reviewing and editing, whether built by hand, imported or produced by a **Generation**; saving it is how the user accepts it.
_Avoid_: Preview, pending quiz

**Rating**:
A user's current thumbs up or thumbs down on a **Question**, given once its correct answer has been revealed. A thumbs down marks it as needing a fix and may carry a reason; a thumbs up marks it as an example of what good **Questions** look like.
_Avoid_: Flag, feedback, vote, like

### Generation

**Study Notes**:
The user's own learning material, kept with a **Quiz** and used as the only source of facts when generating **Questions**.
_Avoid_: Notes, document, source, material

**Generation**:
One request to the **Provider**'s LLM to produce **Questions** from a **Quiz**'s **Study Notes**; it either yields a **Draft** or fails. A new quiz, "generate more" and "regenerate a question" are each a Generation.
_Avoid_: Job, run, AI import

**Provider**:
The company whose LLM runs every **Generation** on this server and which receives the **Study Notes**; users are told who it is before they generate.
_Avoid_: Vendor, backend, AI service
