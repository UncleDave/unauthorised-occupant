package main

import (
	"fmt"
	"io"
	"os"
)

const printerReport = "IAN / TEST PAGE\r\n\r\nThis printer is currently experiencing a paper jam.\r\n\r\nPAPER TYPE: hay\r\nFIRMWARE: frightened\r\nPAGES PRINTED: one regrettable horse\r\n\r\nIf this problem persists, try turning him off and turning him into a field.\r\n"

func writePrinterReport(desktop string) (string, error) {
	root, err := os.OpenRoot(desktop)
	if err != nil {
		return "", err
	}
	defer root.Close()
	for i := 1; i <= 20; i++ {
		name := "OCCUPANT - IAN TEST PAGE.txt"
		if i > 1 {
			name = fmt.Sprintf("OCCUPANT - IAN TEST PAGE (%d).txt", i)
		}
		f, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = io.WriteString(f, printerReport)
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return "", err
		}
		return name, nil
	}
	return "", fmt.Errorf("all desktop evidence filenames are occupied")
}
