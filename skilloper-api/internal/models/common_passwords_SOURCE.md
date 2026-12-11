# Common passwords list

`common_passwords.txt` holds the entries of 15 to 72 bytes from SecLists'
[`Passwords/Common-Credentials/100k-most-used-passwords-NCSC.txt`](https://github.com/danielmiessler/SecLists/blob/master/Passwords/Common-Credentials/100k-most-used-passwords-NCSC.txt),
lowercased, deduplicated and sorted, without the dump debris in the source
(hashcat `$hex[...]` entries, file names, IP addresses, email addresses and
mis-encoded text). Shorter ones are already refused by length.
The top 10,000 list has only one entry that long, so the 100,000 list is used.

To rebuild it:

```bash
curl -sL https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/Common-Credentials/100k-most-used-passwords-NCSC.txt \
  | tr -d '\r' | awk 'length($0)>=15 && length($0)<=72' | tr 'A-Z' 'a-z' \
  | grep -vE '\$hex\[|@|:|\.txt|[РС]' | LC_ALL=C sort -u > common_passwords.txt
```

## Licence

SecLists is released under the MIT License:

> MIT License
>
> Copyright (c) 2018 Daniel Miessler
>
> Permission is hereby granted, free of charge, to any person obtaining a copy
> of this software and associated documentation files (the "Software"), to deal
> in the Software without restriction, including without limitation the rights
> to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
> copies of the Software, and to permit persons to whom the Software is
> furnished to do so, subject to the following conditions:
>
> The above copyright notice and this permission notice shall be included in all
> copies or substantial portions of the Software.
>
> THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
> IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
> FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
> AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
> LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
> OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
> SOFTWARE.
