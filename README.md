# archive-nostr-media

Download notes and media from Nostr notes using nak

Have golang installed at least version 1.24. If you are on OSX, you can install golang with:

```sh
brew install go
```

To install nak: 

 ```sh
 go install github.com/fiatjaf/nak@latest
 ```
 or download a [binary](https://github.com/fiatjaf/nak/releases).


Then run: 

```sh 
nak fetch npub1... --relay wss://relay.damus.io --kind 1> events.json
```
this will grab all notes from the user and save them to events.json

Then we need to grab our media files by looking at the links from the events.json file. This is assuming most of the media is on nostr.build and primal.

Update the values in the download_nostr_images.go file to match your json file and output directory.

```go
jsonFile := "bk_events_damus_2MAY2022_8JUN2023.json"
outputDir := "downloaded_media_2022-05-02_2023-06-08"
urlPattern := `https://[\\s"]+\\.(jpg|jpeg|png|gif|webp|bmp|svg|tiff|mp4|mov|avi|mkv|webm|m4v)`
```

Finally run the go program:

```sh
go run download_nostr_images.go
```
