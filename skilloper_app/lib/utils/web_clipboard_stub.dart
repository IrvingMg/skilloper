/// Used outside the browser, such as in VM tests, where there is no DOM.
Future<bool> copyToClipboard(String text) => Future.value(false);
