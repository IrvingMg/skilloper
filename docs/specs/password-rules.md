# Spec: Password rules

Status: ready-for-agent

Related: [GLOSSARY](../../GLOSSARY.md), [Admin bootstrap, recovery and file secrets](admin-bootstrap-recovery-and-file-secrets.md)

## Problem Statement

Passwords must be 8-72 characters with an uppercase letter, a lowercase letter and a digit. That pushes users towards passwords like `Password1`, which meet every rule and are among the first an attacker tries, while a long passphrase of plain words is refused for having no capital or digit. NIST SP 800-63B (revision 4) advises the opposite: require no mix of character types, require length instead, and refuse common or breached passwords. For accounts protected by a password alone, which is every Skilloper account until MFA exists, it asks for at least 15 characters. The server doesn't check against common passwords at all, so `Password123` passes today.

## Solution

A password is valid when it is 15 to 72 bytes long, isn't on a built-in list of common passwords, and isn't the user's username or "skilloper". No character types are required. The same rules apply wherever a password is set: signup, changing it in the app, the first **Admin**'s password, and `reset-password`. The app states these rules. Existing passwords keep working until their owner changes them.

## User Stories

1. As a user signing up, I want to use a long passphrase of plain words, like `correct horse battery staple`, without being made to add capitals and digits, so that my password is easy to remember and hard to guess.
2. As a user signing up, I want any characters allowed, spaces, accents and symbols included, so that I can use the passphrase I want.
3. As a user signing up, I want a password shorter than 15 characters refused with a message saying the minimum, so that I know what to change.
4. As a user signing up, I want a password longer than 72 bytes refused with a message saying the maximum, so that I'm never given a password whose tail is silently ignored.
5. As a user signing up, I want a common password refused with a message saying it's too common, so that I don't pick one attackers try first.
6. As a user, I want common passwords recognised whatever their case, so that capitalizing a common password doesn't sneak it through.
7. As a user, I want a password equal to my username, or to "skilloper", refused as too common, so that the most obvious guesses don't work.
8. As a user signing up, I want the form to show "15 or more characters" before I type, so that I'm not refused for a rule I wasn't shown.
9. As a user signing up, I want the form to stop a too-short password before sending it, so that I get the message straight away.
10. As a user, I want the server's message shown when it refuses a common password, which the app can't check itself, so that I know why the password was refused.
11. As a user changing my password in the app, I want the same rules and messages as at signup, so that the rules are the same everywhere.
12. As an existing user with a password that breaks the new rules, I want to keep logging in with it, so that the new rules don't lock me out.
13. As an existing user, I want the new rules applied only when I next change my password, so that I'm not forced to change it now.
14. As an existing user, I want to be allowed a new password that differs from the old one only in ways the old rules required, such as dropping the digit, so that moving to a passphrase is easy.
15. As the **Operator**, I want the first Admin's password to follow the same rules, so that the most powerful account is no weaker than the others.
16. As the Operator, I want `reset-password` to follow the same rules, so that a reset can't set a weak password.
17. As the Operator, I want the common-password check done on the server without calling any outside service, so that no password data leaves my server.
18. As the Operator, I want the list of common passwords built into the server, so that there's nothing to download or configure.
19. As an API client, I want distinct error codes for "wrong length" and "too common", so that I can show the right message.

## Implementation Decisions

- **Length.** The minimum goes from 8 to 15. The maximum stays 72, counted in bytes, because bcrypt ignores anything after 72 bytes. That's 72 ASCII characters and fewer for accented or non-Latin ones; messages keep saying "72 characters", as today.
- **No character types.** The uppercase, lowercase and digit check is removed from the server and the app.
- **Common passwords.** A list is built into the server binary. It's the top 10,000 or so from a permissively licensed source (for example SecLists, MIT), keeping only entries of at least 15 bytes, since shorter ones are already refused by length. The source and licence are recorded next to the list. Matching ignores case.
- **Words specific to this site.** A password equal to the normalized username or to "skilloper", ignoring case, is refused as too common. Signup checks it against the username being registered; a password change checks it against the user's own.
- **One rule check.** A single password rule check in the models module is used by signup, password change, Admin bootstrap and `reset-password`. Login never checks the rules, which is how old passwords keep working.
- **Error codes.** `INVALID_PASSWORD` stays for length, with the new numbers in its message. `WEAK_PASSWORD` is replaced by `COMMON_PASSWORD`, used for list matches, the username and "skilloper"; its message doesn't say which of them matched. Both are validation errors with the existing status code.
- **No outside service** (such as Have I Been Pwned) is called.
- **App.**
  - The signup and profile screens drop their character-type checks and show "15 or more characters" as the hint.
  - They check length before sending.
  - The error message mapping handles `COMMON_PASSWORD` and drops `WEAK_PASSWORD`.
  - The common-password check stays on the server only, so the app doesn't ship the list.
- **Docs and config.**
  - The API reference gets the new rules and error codes.
  - The API README gets the `ADMIN_PASSWORD` rules.
  - `.env.example` replaces its sample Admin password `Admin123!` with a passphrase of 15+ characters.
- **Test fixtures.** The shared test password in the API test harness (`Password123`) and sample passwords in other Go and Flutter tests are replaced by a passphrase that passes the new rules.

### Delivery order

This comes after [Admin bootstrap, recovery and file secrets](admin-bootstrap-recovery-and-file-secrets.md), so `reset-password` already shares the rule check. Ship it as one commit: server rules, app screens and docs together, so the app never shows rules the server doesn't apply.

## Testing Decisions

- Good tests check what a client sees: the status code and error code for a given password, and whether login works afterwards. They don't check how the list is loaded or searched.
- **Unit test of the rule check** (existing style of the model validation tests). A table covering:
  - 14 and 15 bytes
  - 72 and 73 bytes
  - a multi-byte password just over 72 bytes but under 72 characters
  - a long all-lowercase passphrase accepted
  - a listed common password in its original, upper and mixed case
  - the username and "skilloper" in different cases
- **Seam A (existing): the API router over HTTP**, using the existing test harness:
  - `POST /users` with a valid Invite and `PUT /users/me/password` refuse too-short, too-long, common and username-equal passwords with the right error codes, and accept a passphrase.
  - A user stored with an 8-character password made under the old rules, inserted directly as the harness already does for test users, can still log in.
  - Prior art: the existing signup and password-change tests.
- **Admin bootstrap and `reset-password`:** add one case each refusing a too-short password to their tests from the bootstrap spec.
- **Flutter:** the screens have no widget tests, as in earlier specs. The error message mapping is covered if it has tests already; otherwise nothing new.

## Out of Scope

- MFA. It's planned and will get its own spec later. With MFA, NIST allows an 8-character minimum, which can be revisited then.
- Checking passwords against an outside breach service.
- Forcing existing users to change passwords that break the new rules, or flagging them.
- A password strength meter in the app.
- Moving from bcrypt to Argon2id. bcrypt at cost 13 remains acceptable.
- Banning context words other than the username and "skilloper".

## Further Notes

- The first Admin's password is checked only when there is no Admin yet. An existing Admin's weaker password keeps working until it's changed in the app or with `reset-password`.
- Story 14 needs no work of its own. It's listed so nobody adds an "old and new passwords too similar" check: the only comparison kept is the existing refusal of a new password identical to the current one.
