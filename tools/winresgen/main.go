package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/leaanthony/winicon"
	"github.com/tc-hib/winres"
)

func main() {
	pngPath := flag.String("png", "", "source PNG icon")
	icoPath := flag.String("ico", "build/windows/icon.ico", "destination ICO file")
	sysoPath := flag.String("syso", "movfit_resources_windows_amd64.syso", "destination Windows resource object")
	manifestPath := flag.String("manifest", "build/windows/wails.exe.manifest", "Windows application manifest")
	flag.Parse()

	if *pngPath == "" {
		fatal("missing -png")
	}
	if err := os.MkdirAll(filepath.Dir(*icoPath), 0755); err != nil {
		fatal("creating icon directory: %v", err)
	}
	if err := generateICO(*pngPath, *icoPath); err != nil {
		fatal("generating ico: %v", err)
	}
	if err := generateSyso(*icoPath, *manifestPath, *sysoPath); err != nil {
		fatal("generating syso: %v", err)
	}
}

func generateICO(pngPath, icoPath string) error {
	source, err := os.Open(pngPath)
	if err != nil {
		return err
	}
	defer source.Close()

	output, err := os.Create(icoPath)
	if err != nil {
		return err
	}
	defer output.Close()

	return winicon.GenerateIcon(source, output, []int{256, 128, 64, 48, 32, 16})
}

func generateSyso(icoPath, manifestPath, sysoPath string) error {
	iconFile, err := os.Open(icoPath)
	if err != nil {
		return err
	}
	defer iconFile.Close()

	ico, err := winres.LoadICO(iconFile)
	if err != nil {
		return err
	}

	manifestData, err := os.ReadFile(manifestPath)
	if err != nil {
		return err
	}
	manifest, err := winres.AppManifestFromXML(manifestData)
	if err != nil {
		return err
	}

	rs := winres.ResourceSet{}
	if err := rs.SetIcon(winres.RT_ICON, ico); err != nil {
		return err
	}
	rs.SetManifest(manifest)

	output, err := os.Create(sysoPath)
	if err != nil {
		return err
	}
	defer output.Close()

	return rs.WriteObject(output, winres.ArchAMD64)
}

func fatal(format string, args ...interface{}) {
	_, _ = fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
