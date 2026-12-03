package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const sampleName = "EXHIBIT-A.txt"

func initDesk(data string) error {
	for _, d := range []string{"Bait", "Stash", "Office"} {
		dir, err := os.OpenRoot(filepath.Join(data, d))
		if err != nil {
			if err = os.Mkdir(filepath.Join(data, d), 0700); err != nil && !os.IsExist(err) {
				return err
			}
			dir, err = os.OpenRoot(filepath.Join(data, d))
			if err != nil {
				return err
			}
		}
		_ = dir.Close()
	}
	marker := filepath.Join(data, ".desk-seeded")
	if _, err := os.Stat(marker); os.IsNotExist(err) {
		if err = exclusiveDocument(data, "Bait", sampleName, "EXHIBIT A\r\n\r\nI left this here on purpose.\r\n"); err != nil && !os.IsExist(err) {
			return err
		}
		return os.WriteFile(marker, []byte("yes\n"), 0600)
	}
	return nil
}

// OpenRoot constrains nested operations. Also reject an entire substituted folder.
func openDesk(data, name string) (*os.Root, error) {
	path := filepath.Join(data, name)
	v, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !v.IsDir() || v.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("%s is not a plain directory", name)
	}
	resolved, err := filepath.EvalSymlinks(path)
	base, e := filepath.EvalSymlinks(data)
	if err != nil {
		return nil, err
	}
	if e != nil {
		return nil, e
	}
	rel, e := filepath.Rel(base, resolved)
	if e != nil || !strings.EqualFold(rel, name) {
		return nil, fmt.Errorf("%s redirects outside its desk", name)
	}
	return os.OpenRoot(path)
}
func exclusiveDocument(data, folder, name, body string) error {
	if !plainFile(name) {
		return fmt.Errorf("invalid file name")
	}
	root, err := openDesk(data, folder)
	if err != nil {
		return err
	}
	defer root.Close()
	f, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = io.WriteString(f, body)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		_ = root.Remove(name)
	}
	return err
}
func createDatedDocument(data, name, body string) (string, error) {
	for i := 0; i < 1000; i++ {
		candidate := name
		if i > 0 {
			ext := filepath.Ext(name)
			candidate = fmt.Sprintf("%s-%03d%s", strings.TrimSuffix(name, ext), i, ext)
		}
		err := exclusiveDocument(data, "Office", candidate, body)
		if os.IsExist(err) {
			continue
		}
		return candidate, err
	}
	return "", fmt.Errorf("office is full")
}
func items(data, folder string) []string {
	root, err := openDesk(data, folder)
	if err != nil {
		return nil
	}
	defer root.Close()
	dir, err := root.Open(".")
	if err != nil {
		return nil
	}
	defer dir.Close()
	ds, err := dir.ReadDir(-1)
	if err != nil {
		return nil
	}
	var ns []string
	for _, d := range ds {
		// Keep the boundary boring: only top-level, small, regular files. Receipts stay put.
		if !plainFile(d.Name()) || strings.HasPrefix(d.Name(), ".") || strings.HasSuffix(strings.ToLower(d.Name()), ".receipt.txt") {
			continue
		}
		info, e := d.Info()
		if e == nil && info.Mode().IsRegular() && info.Size() <= 10<<20 {
			ns = append(ns, d.Name())
		}
	}
	sort.Strings(ns)
	return ns
}
func relocate(data, from, to, name string) error {
	if !plainFile(name) {
		return fmt.Errorf("invalid file name")
	}
	a, err := openDesk(data, from)
	if err != nil {
		return err
	}
	defer a.Close()
	b, err := openDesk(data, to)
	if err != nil {
		return err
	}
	defer b.Close()
	st, err := a.Lstat(name)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() || st.Size() > 10<<20 {
		return fmt.Errorf("not a small, regular file")
	}
	// Copy exclusively, flush, and only then remove the known source. An interruption
	// can leave two copies, never zero. No overwrite even during restoration.
	f, err := a.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(st, opened) {
		return fmt.Errorf("source changed")
	}
	out, err := b.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(f, (10<<20)+1))
	if err == nil && n != st.Size() {
		err = fmt.Errorf("source size changed")
	}
	if err == nil {
		err = out.Sync()
	}
	if e := out.Close(); err == nil {
		err = e
	}
	if err != nil {
		_ = b.Remove(name)
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	check, err := a.Lstat(name)
	if err != nil {
		return err
	}
	if !os.SameFile(st, check) || !st.ModTime().Equal(check.ModTime()) || st.Size() != check.Size() {
		return fmt.Errorf("source changed; copy kept")
	}
	return a.Remove(name)
}
func confiscate(data, name string) error {
	if err := relocate(data, "Bait", "Stash", name); err != nil {
		return err
	}
	_ = exclusiveDocument(data, "Bait", name+".receipt.txt", "OFFICE OF TEMPORARY POSSESSION\r\n\r\nThe item has been taken into protective custody.\r\nUse the tray menu to recover it. No ransom required.\r\n")
	return nil
}
func recoverFile(data, name string) error {
	if err := relocate(data, "Stash", "Bait", name); err != nil {
		return err
	}
	// Keep the receipt as a souvenir; it is never selected as bait again.
	return nil
}
