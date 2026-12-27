# book-uploader

A one-page uploader for a [Kavita](https://www.kavitareader.com/) book library. Pick or drop any number of PDF files, give each a title (the file name by default), and each is saved as `/book/<title>/<file>`. Books with the same title, or a title that already exists, share a folder.

There is no login: put it behind something that limits who can reach it.

- A file is streamed to disk as it arrives, so its size is not limited by memory.
- A book that is already there is never overwritten (`409`).
- A half-written upload is never visible to Kavita as a book, and an interrupted one leaves nothing behind.

Kavita shows the new books after its next library scan.

## Usage

```yaml
services:
  book-uploader:
    image: ghcr.io/fa0311/book-uploader:latest
    restart: unless-stopped
    user: "1000:1000" # the owner of the library folder
    ports:
      - "8080:8080"
    volumes:
      - /path/to/kavita/book:/book
```
