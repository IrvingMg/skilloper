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

**Attempt**:
One play of a **Quiz** from start to finish, in the **Quiz**'s mode. It ends either completed, with a score, or abandoned, without one.
_Avoid_: Run, try, session, result

**Last score**:
The score of a user's latest completed **Attempt** at a **Quiz**, read as Low (under 60%), Medium (60–79%) or High (80% and up). A **Quiz** without a completed **Attempt** is Not tried.
_Avoid_: Progress, mastery, status, level, grade

**Collection**:
A user's named group of **Quizzes**, which can sit inside another **Collection**; a **Quiz** is in at most one.
_Avoid_: Folder, category, tag

**Rating**:
A user's current thumbs up or thumbs down on a **Question**, given once its correct answer has been revealed or while reviewing a **Draft**. A thumbs down marks it as needing a fix and may carry several quick reasons and a note; a thumbs up marks it as an example of what good **Questions** look like. When a thumbs-down **Question** is fixed, its reasons and note are kept in the user's feedback log so later **Generations** still learn from them.
_Avoid_: Flag, feedback, vote, like

### Generation

**Study Notes**:
The user's own learning material, given with each **Generation** and used as the only source of facts for its **Questions**; Skilloper never stores it.
_Avoid_: Notes, document, source, material

**Generation**:
One request to the **Provider**'s LLM to produce **Questions** from the user's **Study Notes**; it either yields a **Draft** or fails. A new quiz, "generate more" and "regenerate a question" are each a Generation.
_Avoid_: Job, run, AI import

**Provider**:
The company whose LLM runs every **Generation** on this server and which receives the **Study Notes**; users are told who it is before they generate.
_Avoid_: Vendor, backend, AI service

**Quota**:
How many **Questions** a user may ask **Generations** for in a rolling 24 hours, one number for the whole server set in **Server settings**; **Admins** have none. A **Generation** counts unless it failed without a reply from the **Provider**.
_Avoid_: Credits, allowance, limit

### Accounts

**Operator**:
The person who runs a Skilloper server and has access to its host and configuration; they choose the **Provider**, keep the secrets and security limits, create the first **Admin** and are the only one who can reset a forgotten password. Changing what they control means restarting the server.
_Avoid_: Owner, host, sysadmin

**Admin**:
A user who also manages the server from inside the app: setting other users' **Plans**, creating **Invites** and changing **Server settings**. An Admin keeps every feature an ordinary user has. The first is created by the **Operator** when the server first starts; an existing user never becomes an Admin automatically.
_Avoid_: Superuser, root, operator

**Server settings**:
The choices an **Admin** can change while the server runs, which apply to every user: the **Provider**'s model, the **Quota**, how large a **Generation** may be, and how people sign up. Everything else is the **Operator**'s configuration.
_Avoid_: Config, configuration, preferences, admin settings

**Plan**:
The tier a user is on, either Free or **Premium**, deciding which features they may use.
_Avoid_: Tier, subscription, role

**Premium**:
The **Plan** that unlocks the features that cost money to run, **Generation** being the first; it is granted by an admin for now, and admins always have it.
_Avoid_: Pro, paid, can-generate, generation access

**Invite**:
A single-use, expiring code an admin gives someone so they can create an account while signup is closed to the public; it sets the new account's **Plan**.
_Avoid_: Invitation link, referral, token
