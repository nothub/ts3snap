package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path"
)

type Snapshot struct {
	Version int    `json:"version,string"`
	Salt    string `json:"salt"`
	Data    string `json:"data"`
	// Files holds server files that TeamSpeak leaves out of its snapshot,
	// keyed by path in channel 0. With a secret they go to FilesSealed instead.
	Files       map[string][]byte `json:"files,omitempty"`
	FilesSealed []byte            `json:"files_sealed,omitempty"`
	// Bans holds the server's bans. With a secret they go to BansSealed.
	Bans       []Ban  `json:"bans,omitempty"`
	BansSealed []byte `json:"bans_sealed,omitempty"`
}

func (snap *Snapshot) setFiles(files map[string][]byte, secret string) {
	if len(files) == 0 {
		return
	}
	if secret == "" {
		snap.Files = files
		return
	}
	snap.FilesSealed = sealJSON(secret, files)
}

func (snap *Snapshot) files(secret string) map[string][]byte {
	files := snap.Files
	if snap.FilesSealed != nil {
		unsealJSON(secret, snap.FilesSealed, &files, "files")
	}
	for p := range files {
		if path.Dir(p) != iconDir {
			log.Fatalf("Unsupported file in snapshot: %s", p)
		}
	}
	return files
}

func (snap *Snapshot) setBans(bans []Ban, secret string) {
	if len(bans) == 0 {
		return
	}
	if secret == "" {
		snap.Bans = bans
		return
	}
	snap.BansSealed = sealJSON(secret, bans)
}

func (snap *Snapshot) bans(secret string) []Ban {
	bans := snap.Bans
	if snap.BansSealed != nil {
		unsealJSON(secret, snap.BansSealed, &bans, "bans")
	}
	return bans
}

func sealJSON(secret string, v any) []byte {
	plain, err := json.Marshal(v)
	if err != nil {
		log.Fatalln(err.Error())
	}
	sealed, err := seal(secret, plain)
	if err != nil {
		log.Fatalln(err.Error())
	}
	return sealed
}

// unsealJSON decrypts sealed into v. what names the content in errors.
func unsealJSON(secret string, sealed []byte, v any, what string) {
	if secret == "" {
		log.Fatalf("Snapshot contains encrypted %s, secret (--secret) is required!", what)
	}
	plain, err := unseal(secret, sealed)
	if err != nil {
		log.Fatalf("Unable to decrypt snapshot %s, wrong secret?", what)
	}
	if err := json.Unmarshal(plain, v); err != nil {
		log.Fatalln(err.Error())
	}
}

// save writes snap to filePath. With exclusive, an existing file is an error.
func save(snap Snapshot, filePath string, exclusive bool) {
	log.Printf("Saving file: %s\n", filePath)

	bytes, err := json.Marshal(snap)
	if err != nil {
		log.Fatalln(err.Error())
	}

	mode := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	if exclusive {
		mode |= os.O_EXCL
	}
	f, err := os.OpenFile(filePath, mode, 0640)
	if errors.Is(err, fs.ErrExist) {
		log.Fatalf("Snapshot file already exists: %s", filePath)
	}
	if err != nil {
		log.Fatalln(err.Error())
	}
	_, err = f.Write(bytes)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		log.Fatalln(err.Error())
	}
}

func load(filePath string) (snap Snapshot) {
	log.Printf("Loading file: %s\n", filePath)

	bytes, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatalln(err.Error())
	}

	err = json.Unmarshal(bytes, &snap)
	if err != nil {
		log.Fatalln(err.Error())
	}

	return snap
}
