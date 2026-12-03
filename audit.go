package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"time"
)

const auditPath = "actions.json"
const maxAudit = 60

type actionRecord struct {
	At       time.Time `json:"at"`
	Action   string    `json:"action"`
	Result   string    `json:"result"`
	Recovery string    `json:"recovery,omitempty"`
}

func readActions(root *os.Root) ([]actionRecord, error) {
	st, err := root.Lstat(auditPath)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > 128<<10 {
		return nil, fs.ErrInvalid
	}
	f, err := root.Open(auditPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !os.SameFile(st, opened) {
		return nil, fs.ErrInvalid
	}
	var list []actionRecord
	data, err := io.ReadAll(io.LimitReader(f, (128<<10)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > 128<<10 || json.Unmarshal(data, &list) != nil || len(list) > maxAudit {
		return nil, fs.ErrInvalid
	}
	return list, nil
}
func appendAction(data string, e actionRecord) error {
	root, err := os.OpenRoot(data)
	if err != nil {
		return err
	}
	defer root.Close()
	list, err := readActions(root)
	if err != nil {
		return err
	}
	list = append(list, e)
	if len(list) > maxAudit {
		list = list[len(list)-maxAudit:]
	}
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(data, ".actions-")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(name, root.Name()+string(os.PathSeparator)+auditPath)
}
func actionSummary(data string) (string, error) {
	root, err := os.OpenRoot(data)
	if err != nil {
		return "", err
	}
	defer root.Close()
	list, err := readActions(root)
	if err != nil {
		return "", err
	}
	if len(list) == 0 {
		return "No consequential actions have been recorded.", nil
	}
	var b strings.Builder
	for i := len(list) - 1; i >= 0; i-- {
		e := list[i]
		fmt.Fprintf(&b, "%s  |  %s\r\n%s\r\n", e.At.Local().Format("2006-01-02 15:04"), e.Action, e.Result)
		if e.Recovery != "" {
			fmt.Fprintf(&b, "Recovery: %s\r\n", e.Recovery)
		}
		b.WriteString("\r\n")
	}
	return b.String(), nil
}
