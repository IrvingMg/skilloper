# Study Notes are not stored

Skilloper keeps no copy of a user's **Study Notes**. Every Generation (new, generate more, regenerate) carries the notes in its request, the server holds them in memory only while the Provider call runs, and the app keeps them in memory for the current editing session so the user gives them once per session. Before this, the notes were stored in plain text on the Quiz for as long as it existed, and on each Generation for 7 days, with no way for the user to see or remove them. Study Notes can be someone else's confidential material (internal docs pasted from work), and storing nothing lets us say so plainly in the privacy notice: the notes go to the Provider and nowhere else.

Storing them bought only one thing: not asking for the notes again. It saved no tokens, because every follow-up Generation sends the whole notes to the Provider either way. Without stored notes, follow-ups also work on any Quiz, including ones built by hand or imported, and users can bring updated notes.

The same holds for files. When PDF or Word input arrives and files are sent to the Provider as they are, the app keeps the file in memory for the session and sends it again with each follow-up. Their cost is handled by prompt caching, a file size and page limit, and a Quota that accounts for input size, all part of that feature's spec.

## Considered Options

- **Keep the notes on the Quiz and let the user remove them**: keeps the convenience, but the operator still holds material users may not have meant to leave with us, and the code keeps a copy step and a "quiz has no notes" path.
- **Encrypt the stored notes**: adds key management, and the operator can still decrypt them.
- **Store files in object storage**: new infrastructure, no privacy gain over the database.
- **Keep the file at the Provider and store its `file_id`**: saves re-uploading large files, but the model still reads the whole document on every call, so it costs the same tokens, ties the code to each Provider's file API, and leaves a copy we must delete. Revisit only if re-uploading files on each follow-up turns out to be a real problem.
