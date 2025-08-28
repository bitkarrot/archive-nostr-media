# archive-nostrnotes

Download noates and media from Nostr notes.

```sh 
nak fetch npub1... --relay wss://relay.damus.io > events.json
```
this will grab all notes from the user and save them to events.json

Then we need to grab our media files by looking at the links from the events.json file.
This is assuming most of the media is on nostr.build and primal

Have golang installed at least version 1.24

```sh
go run download_nostr_images.go
```
