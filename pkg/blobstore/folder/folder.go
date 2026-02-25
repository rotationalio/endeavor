package folder

type FolderBlobStore struct {
	Path string
}

func Open(path string) (_ *FolderBlobStore, err error) {
	//FIXME: TODO: load the folder as the blob store
	return &FolderBlobStore{Path: path}, nil
}
