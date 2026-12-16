## Install on a Mac

Paste this into Terminal. It works on Apple silicon and Intel, and puts `fujitag` in the current folder:

```sh
curl -fL "https://github.com/rbscholtus/fujitag/releases/download/VERSION/fujitag-VERSION-darwin-$(uname -m | sed s/x86_64/amd64/).tar.gz" | tar xz --strip-components 1 '*/fujitag'
```

fujitag also needs [ExifTool](https://exiftool.org): `brew install exiftool`.

<details>
<summary>Downloaded it with a browser instead?</summary>

macOS will say it can't verify fujitag, because the program isn't signed with an Apple developer account. In Terminal, go to the unpacked folder and run this once:

```sh
xattr -d com.apple.quarantine fujitag
```

</details>

Then start with `./fujitag scrape -limit 3`, or see the [usage guide](https://github.com/rbscholtus/fujitag/blob/VERSION/docs/usage.md).
