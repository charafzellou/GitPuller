package main

import (
	"archive/zip"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

func zipRepositoriesFolder(pseudo string) {
	// Set input_folder to the name of the folder you wish to zip
	input_folder := fmt.Sprintf("../assets/%s", pseudo)
	output_zip := fmt.Sprintf("../assets/%s.zip", pseudo)

	// Create a new ZIP file
	zipFile, err := os.Create(output_zip)
	if err != nil {
		log.Fatalf("Error creating ZIP file: %v\n", err)
	}
	defer zipFile.Close()

	// Create a new ZIP writer
	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	// Walk the folder and add files to the ZIP
	err = filepath.Walk(input_folder, func(filePath string, fileInfo os.FileInfo, err error) error {
		if err != nil {
			log.Fatalf("filepath.Walk() failed : %s", err)
		}

		// Name the entry relative to the folder, which has no entry itself
		name, err := filepath.Rel(input_folder, filePath)
		if err != nil {
			log.Fatalf("filepath.Rel() failed : %s", err)
		}
		if name == "." {
			return nil
		}

		// Create a new file header
		fileHeader, err := zip.FileInfoHeader(fileInfo)
		if err != nil {
			log.Fatalf("zip.FileInfoHeader() failed : %s", err)
		}
		fileHeader.Name = filepath.ToSlash(name)
		if fileInfo.IsDir() {
			fileHeader.Name += "/"
		}

		// Create a writer for the file within the ZIP archive
		writer, err := zipWriter.CreateHeader(fileHeader)
		if err != nil {
			log.Fatalf("zipWriter.CreateHeader() failed : %s", err)
		}

		// check if the file is not a directory
		if !fileInfo.IsDir() {
			// Open and copy the file's contents to the ZIP archive
			file, err := os.Open(filePath)
			if err != nil {
				log.Fatalf("os.Open() failed : %s", err)
			}
			defer file.Close()

			// Copy contents of the file to the ZIP file
			_, err = io.Copy(writer, file)
			if err != nil {
				log.Fatalf("io.Copy() failed : %s", err)
			}
		}

		return nil
	})
	if err != nil {
		fmt.Printf("Error zipping folder : %v\n", err)
		return
	}

	fmt.Printf("Folder '%s' zipped successfully to '%s'\n", input_folder, output_zip)
}
