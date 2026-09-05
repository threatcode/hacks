# paster

Desktop snippet-paster (GUI). Requires GTK+ 3 system libraries:

```sh
# Debian/Ubuntu
sudo apt install libgtk-3-dev
```

It lives in its own Go module so the rest of the repo builds without GTK:

```sh
cd paster && go build ./...
```
