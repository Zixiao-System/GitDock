package gitcore

// #cgo CFLAGS: -I${SRCDIR}
// #cgo LDFLAGS: -lgit2
// #include "gitcore.h"
// #include <stdlib.h>
import "C"
import (
	"errors"
	"time"
	"unsafe"
)

// Repository represents a Git repository
type Repository struct {
	repo *C.gitcore_repo
}

// CommitInfo represents information about a commit
type CommitInfo struct {
	OID       string
	Author    string
	Email     string
	Message   string
	Timestamp time.Time
}

// BranchInfo represents branch information
type BranchInfo struct {
	Name string
}

// Initialize initializes libgit2
func Initialize() error {
	if C.gitcore_init() < 0 {
		return errors.New("failed to initialize libgit2")
	}
	return nil
}

// Shutdown shuts down libgit2
func Shutdown() {
	C.gitcore_shutdown()
}

// InitRepository initializes a new Git repository
func InitRepository(path string, bare bool) (*Repository, error) {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))

	var repo *C.gitcore_repo
	isBare := 0
	if bare {
		isBare = 1
	}

	if C.gitcore_repo_init(cPath, C.int(isBare), &repo) < 0 {
		return nil, errors.New(C.GoString(C.gitcore_last_error()))
	}

	return &Repository{repo: repo}, nil
}

// OpenRepository opens an existing Git repository
func OpenRepository(path string) (*Repository, error) {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))

	var repo *C.gitcore_repo
	if C.gitcore_repo_open(cPath, &repo) < 0 {
		return nil, errors.New(C.GoString(C.gitcore_last_error()))
	}

	return &Repository{repo: repo}, nil
}

// Clone clones a repository
func Clone(url, path string) (*Repository, error) {
	cURL := C.CString(url)
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cURL))
	defer C.free(unsafe.Pointer(cPath))

	var repo *C.gitcore_repo
	if C.gitcore_clone(cURL, cPath, &repo) < 0 {
		return nil, errors.New(C.GoString(C.gitcore_last_error()))
	}

	return &Repository{repo: repo}, nil
}

// Close closes the repository
func (r *Repository) Close() {
	if r.repo != nil {
		C.gitcore_repo_free(r.repo)
		r.repo = nil
	}
}

// Path returns the repository path
func (r *Repository) Path() string {
	if r.repo == nil {
		return ""
	}
	return C.GoString(C.gitcore_repo_path(r.repo))
}

// ListBranches lists all branches in the repository
func (r *Repository) ListBranches() ([]string, error) {
	if r.repo == nil {
		return nil, errors.New("repository is closed")
	}

	var list C.gitcore_branch_list
	if C.gitcore_list_branches(r.repo, &list) < 0 {
		return nil, errors.New(C.GoString(C.gitcore_last_error()))
	}
	defer C.gitcore_branch_list_free(&list)

	branches := make([]string, 0, list.count)
	if list.count > 0 {
		names := (*[1 << 30]*C.char)(unsafe.Pointer(list.names))[:list.count:list.count]
		for i := 0; i < int(list.count); i++ {
			branches = append(branches, C.GoString(names[i]))
		}
	}

	return branches, nil
}

// CreateBranch creates a new branch
func (r *Repository) CreateBranch(name, target string) error {
	if r.repo == nil {
		return errors.New("repository is closed")
	}

	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))

	var cTarget *C.char
	if target != "" {
		cTarget = C.CString(target)
		defer C.free(unsafe.Pointer(cTarget))
	}

	if C.gitcore_create_branch(r.repo, cName, cTarget) < 0 {
		return errors.New(C.GoString(C.gitcore_last_error()))
	}

	return nil
}

// DeleteBranch deletes a branch
func (r *Repository) DeleteBranch(name string) error {
	if r.repo == nil {
		return errors.New("repository is closed")
	}

	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))

	if C.gitcore_delete_branch(r.repo, cName) < 0 {
		return errors.New(C.GoString(C.gitcore_last_error()))
	}

	return nil
}

// GetHEADCommit gets information about the HEAD commit
func (r *Repository) GetHEADCommit() (*CommitInfo, error) {
	if r.repo == nil {
		return nil, errors.New("repository is closed")
	}

	var info C.gitcore_commit_info
	if C.gitcore_get_head_commit(r.repo, &info) < 0 {
		return nil, errors.New(C.GoString(C.gitcore_last_error()))
	}
	defer C.gitcore_commit_info_free(&info)

	commit := &CommitInfo{
		OID:       C.GoString(&info.oid[0]),
		Author:    C.GoString(info.author),
		Email:     C.GoString(info.email),
		Message:   C.GoString(info.message),
		Timestamp: time.Unix(int64(info.timestamp), 0),
	}

	return commit, nil
}

// ListCommits lists commits starting from a reference
func (r *Repository) ListCommits(ref string, limit int) ([]CommitInfo, error) {
	if r.repo == nil {
		return nil, errors.New("repository is closed")
	}

	var cRef *C.char
	if ref != "" {
		cRef = C.CString(ref)
		defer C.free(unsafe.Pointer(cRef))
	}

	var list C.gitcore_commit_list
	if C.gitcore_list_commits(r.repo, cRef, C.int(limit), &list) < 0 {
		return nil, errors.New(C.GoString(C.gitcore_last_error()))
	}
	defer C.gitcore_commit_list_free(&list)

	commits := make([]CommitInfo, 0, list.count)
	if list.count > 0 {
		cCommits := (*[1 << 30]C.gitcore_commit_info)(unsafe.Pointer(list.commits))[:list.count:list.count]
		for i := 0; i < int(list.count); i++ {
			commits = append(commits, CommitInfo{
				OID:       C.GoString(&cCommits[i].oid[0]),
				Author:    C.GoString(cCommits[i].author),
				Email:     C.GoString(cCommits[i].email),
				Message:   C.GoString(cCommits[i].message),
				Timestamp: time.Unix(int64(cCommits[i].timestamp), 0),
			})
		}
	}

	return commits, nil
}
