package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/efeertugrul/fileToProject/internal/adapters/filesystem"
	"github.com/efeertugrul/fileToProject/internal/core/usecases"
)

func main() {
	mode := flag.Int("mode", 0, "0: Create project folders and files\n1: Create project tree structure")
	inputFile := flag.String("input", "", "Input file containing directory structure")
	outputDir := flag.String("output", ".", "Output directory where structure will be created")
	path := flag.String("path", ".", "Project path to create structure tree")
	workspaceRoot := flag.String("workspace", ".", "Workspace root to sandbox reads/writes")
	flag.Parse()

	localFS, err := filesystem.NewLocalFS(*workspaceRoot, nil)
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

		treeContent, err := os.ReadFile(*inputFile)
		if err != nil {
			fmt.Printf("Error reading input file: %v\n", err)
			os.Exit(1)
		}

		root, err := treeUsecase.ParseTreeText(string(treeContent))
		if err != nil {
			fmt.Printf("Error parsing structure: %v\n", err)
			os.Exit(1)
		}

		if err := localFS.CreateFromTree(*outputDir, root); err != nil {
			fmt.Printf("Error creating project structure: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Project structure created successfully.")
	case 1:
		root, err := treeUsecase.BuildTree(*path)
		if err != nil {
			fmt.Printf("Error creating tree: %v\n", err)
			os.Exit(1)
		}

		fmt.Print(treeUsecase.RenderTree(root))
	default:
		fmt.Println("Invalid mode.")
		flag.Usage()
		os.Exit(1)
	}
}
