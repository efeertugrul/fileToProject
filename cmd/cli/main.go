package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/efeertugrul/fileToProject/internal/adapters/filesystem"
	"github.com/efeertugrul/fileToProject/internal/core/usecases"
)

func main() {
	denyListFile := flag.String("deny-list-file", "", "Path to deny list file")
	denyList := flag.String("deny-list", "", "Comma-separated list of deny patterns")
	mode := flag.Int("mode", 0, "0: create structure from tree text, 1: print project tree")
	inputFile := flag.String("input", "", "Input file containing directory structure")
	outputDir := flag.String("output", ".", "Output directory where structure will be created")
	path := flag.String("path", ".", "Project path to print structure tree")
	workspaceRoot := flag.String("workspace", ".", "Workspace root to sandbox reads/writes")
	flag.Parse()

	var denyListSlice []string
	if *denyList != "" {
		denyListSlice = strings.Split(*denyList, ",")
	}
	if *denyListFile != "" {
		if strings.Contains(*denyListFile, "~") {
			homeDir, err := os.UserHomeDir()
			if err != nil {
				fmt.Printf("Error getting home directory: %v\n", err)
				os.Exit(1)
			}

			*denyListFile = strings.ReplaceAll(*denyListFile, "~", homeDir)
		}

		fileContent, err := os.ReadFile(*denyListFile)
		if err != nil {
			log.Fatalf("failed to read deny list file: %v", err)
		}

		denyListSlice = append(denyListSlice, strings.Split(string(fileContent), "\n")...)
	}

	localFS, err := filesystem.NewLocalFS(*workspaceRoot, denyListSlice)
	if err != nil {
		fmt.Printf("Error initializing filesystem adapter: %v\n", err)
		os.Exit(1)
	}

	treeUsecase := usecases.NewTreeUsecase(localFS)
	switch *mode {
	case 0:
		if *inputFile == "" {
			fmt.Println("Error: input file must be specified with -input")
			flag.Usage()
			os.Exit(1)
		}
		content, err := os.ReadFile(*inputFile)
		if err != nil {
			fmt.Printf("Error reading input file: %v\n", err)
			os.Exit(1)
		}
		node, err := treeUsecase.ParseTreeText(string(content))
		if err != nil {
			fmt.Printf("Error parsing tree text: %v\n", err)
			os.Exit(1)
		}
		if err := localFS.CreateFromTree(*outputDir, node); err != nil {
			fmt.Printf("Error creating structure: %v\n", err)
			os.Exit(1)
		}
	case 1:
		node, err := treeUsecase.BuildTree(*path)
		if err != nil {
			fmt.Printf("Error creating tree: %v\n", err)
			os.Exit(1)
		}
		fmt.Print(treeUsecase.RenderTree(node))
	default:
		fmt.Println("Invalid mode")
		flag.Usage()
		os.Exit(1)
	}
}
