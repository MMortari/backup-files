package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/jedib0t/go-pretty/v6/progress"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "backup",
	Short: "Backup files",
}

func main() {
	BackupCmd(rootCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func BackupCmd(rootCmd *cobra.Command) {
	var Source string
	var Destination string

	cmd := &cobra.Command{
		Use:   "run",
		Short: "Faz o backup de uma pasta para outra.",
		Run: func(cmd *cobra.Command, args []string) {
			if Source == "" {
				fmt.Println("Source path not provided")
				return
			}
			if Destination == "" {
				fmt.Println("Destination path not provided")
				return
			}

			start := time.Now()

			backup := Backup{
				Source:      Source,
				Destination: Destination,
			}

			backup.Run()

			fmt.Printf("\nFolder backed up successfully in %s\n", time.Since(start))
		},
	}

	cmd.Flags().StringVarP(&Source, "source", "s", "", "Path da pasta de origem")
	cmd.Flags().StringVarP(&Destination, "destination", "d", "", "Path da pasta de destino")

	rootCmd.AddCommand(cmd)
}

type Backup struct {
	Source      string
	Destination string
	Log         *log.Logger

	TotalBytes int64

	ToBeFiles     []string
	BackupedFiles []string
	Tracker       *progress.Tracker
}

func (b *Backup) Run() error {
	b.Log = b.StartLog(b.Destination)

	b.HandleFromDir(b.Source, b.Destination, false)

	_, tracker := createProgress(b.TotalBytes)
	b.Tracker = tracker

	b.HandleFromDir(b.Source, b.Destination, true)

	time.Sleep(time.Millisecond * 600)

	tracker.MarkAsDone()

	return nil
}

func (b *Backup) HandleFromDir(dirNameSource, dirNameDestination string, move bool) {
	files := b.ListFromDir(dirNameSource)

	for _, dir := range files {
		fullSourcePath := fmt.Sprintf("%s/%s", dirNameSource, dir.Name())
		fullDestinationPath := fmt.Sprintf("%s/%s", dirNameDestination, dir.Name())

		if dir.IsDir() {
			if move && !b.FileExists(fullDestinationPath) {
				b.CreateDir(fullDestinationPath)
			}

			b.HandleFromDir(fullSourcePath, fullDestinationPath, move)
		} else {
			fileInfo, err := dir.Info()
			if err != nil {
				panic(err)
			}
			size := fileInfo.Size()

			if move {
				if !b.FileExists(fullDestinationPath) {
					b.CopyFile(fullSourcePath, fullDestinationPath)
					b.Log.Printf("File copied from %s to %s\n", fullSourcePath, fullDestinationPath)

					if b.Tracker != nil {
						b.Tracker.Increment(size)
						// time.Sleep(time.Millisecond * 500)
					}
				}
			} else {
				b.TotalBytes += size
			}
		}
	}
}
func (b *Backup) ListFromDir(dir string) []os.DirEntry {
	files, err := os.ReadDir(dir)
	if err != nil {
		panic(err)
	}

	return files
}
func (b *Backup) FileExists(dir string) bool {
	if _, err := os.Stat(dir); err == nil {
		return true
	} else {
		return false
	}
}
func (b *Backup) CreateDir(dir string) error {
	b.BackupedFiles = append(b.BackupedFiles, dir)

	return os.MkdirAll(dir, os.ModePerm)
}
func (b *Backup) CopyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		return err
	}

	b.BackupedFiles = append(b.BackupedFiles, dst)

	return destFile.Sync()
}

func (b *Backup) StartLog(dir string) *log.Logger {
	fullPath := fmt.Sprintf("%s/%s.log", dir, time.Now().Format("2006-01-02_15-04-05"))

	f, err := os.OpenFile(fullPath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("error opening file: %v", err)
	}
	defer f.Close()

	Log := log.New(f, "", log.LstdFlags|log.Lshortfile)

	return Log
}

func createProgress(totalSize int64) (*progress.Writer, *progress.Tracker) {
	pw := progress.NewWriter()
	progressTracker := progress.Tracker{
		Message: "Coping file",
		Total:   totalSize,
		Units:   progress.UnitsDefault,
	}
	pw.SetUpdateFrequency(time.Millisecond * 10)
	pw.ShowTime(false)
	pw.AppendTracker(&progressTracker)

	go pw.Render()

	return &pw, &progressTracker
}
