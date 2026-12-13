# Web credential fields are HTML forms

On the web, every field that takes a username or password is drawn by `HtmlCredentialFields`, a real HTML form placed in the page, never by a Flutter text field. Flutter web keeps a text field in the page only while it has focus and shrinks the other fields of an autofill group to nothing, so password managers such as Bitwarden can't find them: they can't fill the login, offer a generated password or save a changed one. A real form with the right `autocomplete` values works with every manager.

Forms for a signed-in user (Change Password, Reset History, Delete Account) also carry the username in a field the user doesn't see, so the manager fills and updates the right saved login. It is visually hidden rather than `type="hidden"`, because managers skip hidden inputs.

The cost is that these fields live outside Flutter: the screen checks them itself and shows one error line instead of errors under each field, and Tab, Enter and the show/hide button are handled by the widget. Off the web (the native apps planned later) the same screens use Flutter fields with autofill hints, which native password managers understand.

## Considered Options

- **Flutter fields with autofill hints on the web too**: what we had; managers can't find the fields.
- **A separate HTML page for credentials outside the Flutter app**: works with managers, but moves the dialogs out of the app and needs its own styling and routing.
