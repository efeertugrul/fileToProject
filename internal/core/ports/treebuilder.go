package ports

import "github.com/efeertugrul/fileToProject/internal/core/entities"

type TreeBuilder interface {
	BuildTree(root string) (*entities.Node, error)
}
