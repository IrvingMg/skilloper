# Spec: Password manager autofill everywhere a password is typed

Status: ready-for-agent

Related: [GLOSSARY](../../GLOSSARY.md), [Password rules](password-rules.md)

## Problem Statement

On the web, password managers such as Bitwarden couldn't fill the sign-in and sign-up forms. Flutter web keeps a text field in the page only while it has focus and shrinks the other fields of an autofill group to nothing, so the manager can't find them. Sign-in and sign-up were fixed by drawing a real HTML form on the web, but every other place that asks for a password still uses Flutter fields:

- **Change Password**, with the current password, a new password and its confirmation
- **Reset History**, which asks for the password before deleting quiz history
- **Delete Account**, which asks for the password before deleting the account

A user with a password manager has to open the manager and copy the password over by hand to change it, reset their history or delete their account. When they change it, the manager doesn't offer to save the new password, so the saved login goes stale and their next sign-in fails.

## Solution

Every form that asks for a username or password works with password managers on the web. The sign-in and sign-up fix becomes one shared widget that draws a real HTML form for a given list of fields, and the three profile dialogs use it. Each profile form also holds the signed-in user's username in a field the user doesn't see, so the manager knows which saved login to fill or update.

The dialogs stay dialogs. Outside the web (the native apps planned later), the same screens use Flutter fields with autofill hints, as sign-in and sign-up already do.

## User Stories

1. As a user with a password manager, I want it to fill my current password in Change Password, so that I don't copy it by hand.
2. As a user with a password manager, I want it to offer a strong generated password for the new password in Change Password, so that I pick a good one easily.
3. As a user with a password manager, I want it to offer to update my saved login after I change my password, so that my next sign-in works.
4. As a user with several saved logins for the same server, I want the manager to fill and update the login of the account I'm signed in with, so that it doesn't guess wrong or save a duplicate.
5. As a user with a password manager, I want it to fill my password when Reset History asks for it, so that confirming doesn't mean copying it over.
6. As a user with a password manager, I want it to fill my password when Delete Account asks for it, for the same reason.
7. As a user, I want the password fields in these dialogs to look and behave like the ones on sign-in and sign-up, including the button that shows or hides the password, so that the app feels consistent.
8. As a keyboard user, I want Tab and Shift+Tab to move through the fields of a dialog in order and then on to its buttons, so that I can complete it without a mouse.
9. As a keyboard user, I want Enter to move to the next field and, on the last field, to submit the dialog, so that I can finish without reaching for the mouse.
10. As a user who makes a mistake in a dialog, I want to see what is wrong (empty field, new password breaking the password rules, confirmation not matching), so that I can fix it.
11. As a user changing my password, I want the password rules shown under the new password, as on sign-up, so that I know what is accepted.
12. As a user whose current password is wrong, I want the dialog to say so and stay open, so that I can try again.
13. As a user, I want the username field the manager reads to stay out of sight and out of the Tab order, so that it doesn't confuse me.
14. As a user signing in or signing up, I want autofill to keep working exactly as it does now after the change.
15. As a future native-app user, I want these dialogs to work with my platform's password manager through autofill hints, so that the native apps aren't left behind.
16. As a developer adding a password field later, I want one widget and a recorded decision to use, so that I don't break autofill again with a plain Flutter field.

## Implementation Decisions

### Shared widget

- The sign-in and sign-up HTML-form widget is renamed `HtmlCredentialFields` and takes an explicit, ordered list of fields instead of switching to a sign-up form when a confirmation controller is given. Sign-in and sign-up move to the new API with no change in behavior.
- Field types:
  - `username`: visible, `autocomplete="username"`, as on sign-in and sign-up today
  - `hiddenUsername`: carries a given username, `autocomplete="username"`, visually hidden and out of the Tab order. It must not be `type="hidden"`, because password managers skip those inputs.
  - `currentPassword`: `autocomplete="current-password"`
  - `newPassword`: `autocomplete="new-password"`, with `minlength` and `passwordrules` matching the password rules, and the password hint under it when one is given
  - `confirmPassword`: `autocomplete="new-password"` with the same limits
- Each field type decides its label, icon, `autocomplete`, length limits and `enterkeyhint`. Every field gets its own controller; the hidden username takes the value instead.
- Kept as they are today: Tab and Shift+Tab between the inputs, handed back to Flutter at the first and last input; Enter moving to the next input and submitting on the last; the show/hide button; the Material-style CSS; the height computed from the visible fields; the empty stub used off the web.

### Profile dialogs

- Change Password: hidden username, current password, new password, confirmation.
- Reset History and Delete Account: hidden username, current password.
- On the web each dialog draws its fields with `HtmlCredentialFields`. Off the web it keeps Flutter fields inside an `AutofillGroup` with the matching hints (`password`, `newPassword`).
- On the web the dialog checks the fields itself, as sign-in does, and shows the first problem as one error line above its buttons. Flutter's form validation can't see fields that live in the HTML form. Off the web the fields keep showing their own errors.
- The checks are the same as today: required fields, the password rules for the new password, the confirmation matching.
- Enter on the last field submits the dialog, Delete Account included. Typing the password is already the confirmation step.
- After a successful password change the app calls `TextInput.finishAutofillContext()`, so that native password managers offer to save the new password.
- The dialogs stay dialogs. If drawing the HTML form inside a dialog turns out to break layering, focus or the backdrop, Change Password moves to a page of its own; the one-field dialogs stay.
- No API changes.

### Decision record

- A new ADR records that on the web every field that takes a username or password goes through `HtmlCredentialFields`, and why: Flutter web fields can't be found by password managers.

## Testing Decisions

- Tests check what the user sees and what reaches the server: which fields are shown, the error shown for bad input, the request sent on submit, the dialog closing or staying open. They don't check the widget's inner structure.
- Unit tests run on the Dart VM, where the HTML form is replaced by its empty stub, so they cover the Flutter fields of the non-web path.
- The profile screen is tested at its existing widget test, which signs in a fake user through `AuthService`. HTTP is faked with `http.runWithClient` and a `MockClient`, as in the results screen and quiz exit tests. Cases:
  - Change Password: an empty field, a new password breaking the rules and a mismatched confirmation each show an error and send nothing; a valid form sends the change, and Enter on the last field submits; an error from the server keeps the dialog open and shows it.
  - Reset History and Delete Account: an empty password shows an error; Enter submits with the password. Delete Account is shown only to users who aren't Admins, so its test signs in an ordinary user.
- Sign-in and sign-up get widget tests in the same style: validation, and the request sent on submit.
- The HTML form is checked by hand in Chrome with Bitwarden: autofill on sign-in, sign-up and all three dialogs; Tab order; the manager offering to update the saved login after a password change; the form behaving correctly inside a dialog.

## Out of Scope

- The invite code on sign-up, which isn't a credential and stays a Flutter field.
- Changing the username, adding email, or recovering a forgotten password; none exist in the app.
- Automated browser tests (`flutter test --platform chrome`) for the HTML form.
- Any change to the password rules or the API.

## Further Notes

- The original fix to sign-in and sign-up is the commit "fix(app): let password managers fill login and sign-up on web", followed by "fix(app): follow field order on Tab in sign-in and sign-up forms".
- Native apps are planned, so the non-web path with autofill hints must keep working.
