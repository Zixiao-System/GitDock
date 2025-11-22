#ifndef GITCORE_H
#define GITCORE_H

#include <stddef.h>
#include <stdint.h>

// Error codes
#define GITCORE_OK 0
#define GITCORE_ERROR -1

// Repository operations
typedef struct gitcore_repo gitcore_repo;

// Initialize libgit2
int gitcore_init(void);

// Shutdown libgit2
void gitcore_shutdown(void);

// Repository operations
int gitcore_repo_init(const char *path, int is_bare, gitcore_repo **out);
int gitcore_repo_open(const char *path, gitcore_repo **out);
void gitcore_repo_free(gitcore_repo *repo);

// Clone repository
int gitcore_clone(const char *url, const char *path, gitcore_repo **out);

// Get repository path
const char* gitcore_repo_path(gitcore_repo *repo);

// Branch operations
typedef struct {
    char **names;
    size_t count;
} gitcore_branch_list;

int gitcore_list_branches(gitcore_repo *repo, gitcore_branch_list *out);
void gitcore_branch_list_free(gitcore_branch_list *list);
int gitcore_create_branch(gitcore_repo *repo, const char *name, const char *target);
int gitcore_delete_branch(gitcore_repo *repo, const char *name);

// Commit operations
typedef struct {
    char oid[41];  // SHA-1 hash
    char *author;
    char *email;
    char *message;
    int64_t timestamp;
} gitcore_commit_info;

int gitcore_get_head_commit(gitcore_repo *repo, gitcore_commit_info *out);
void gitcore_commit_info_free(gitcore_commit_info *info);

// Get commits in a range
typedef struct {
    gitcore_commit_info *commits;
    size_t count;
} gitcore_commit_list;

int gitcore_list_commits(gitcore_repo *repo, const char *ref, int limit, gitcore_commit_list *out);
void gitcore_commit_list_free(gitcore_commit_list *list);

// File operations
typedef struct {
    char *path;
    uint64_t size;
    int is_binary;
} gitcore_file_info;

typedef struct {
    gitcore_file_info *files;
    size_t count;
} gitcore_file_list;

int gitcore_list_files(gitcore_repo *repo, const char *ref, const char *path, gitcore_file_list *out);
void gitcore_file_list_free(gitcore_file_list *list);

int gitcore_get_file_content(gitcore_repo *repo, const char *ref, const char *path,
                              char **content, size_t *size);
void gitcore_content_free(char *content);

// Diff operations
int gitcore_diff(gitcore_repo *repo, const char *old_ref, const char *new_ref,
                 char **patch, size_t *size);

// Tag operations
typedef struct {
    char **names;
    size_t count;
} gitcore_tag_list;

int gitcore_list_tags(gitcore_repo *repo, gitcore_tag_list *out);
void gitcore_tag_list_free(gitcore_tag_list *list);
int gitcore_create_tag(gitcore_repo *repo, const char *name, const char *target, const char *message);

// Error handling
const char* gitcore_last_error(void);

#endif // GITCORE_H
