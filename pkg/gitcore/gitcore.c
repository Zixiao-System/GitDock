#include "gitcore.h"
#include <git2.h>
#include <string.h>
#include <stdlib.h>
#include <stdio.h>

static char error_buffer[1024] = {0};

struct gitcore_repo {
    git_repository *repo;
};

// Set error message
static void set_error(const char *msg) {
    const git_error *e = git_error_last();
    if (e) {
        snprintf(error_buffer, sizeof(error_buffer), "%s: %s", msg, e->message);
    } else {
        snprintf(error_buffer, sizeof(error_buffer), "%s", msg);
    }
}

const char* gitcore_last_error(void) {
    return error_buffer;
}

int gitcore_init(void) {
    return git_libgit2_init();
}

void gitcore_shutdown(void) {
    git_libgit2_shutdown();
}

int gitcore_repo_init(const char *path, int is_bare, gitcore_repo **out) {
    gitcore_repo *repo = (gitcore_repo*)malloc(sizeof(gitcore_repo));
    if (!repo) {
        set_error("Failed to allocate memory");
        return GITCORE_ERROR;
    }

    int error = git_repository_init(&repo->repo, path, is_bare);
    if (error < 0) {
        set_error("Failed to initialize repository");
        free(repo);
        return GITCORE_ERROR;
    }

    *out = repo;
    return GITCORE_OK;
}

int gitcore_repo_open(const char *path, gitcore_repo **out) {
    gitcore_repo *repo = (gitcore_repo*)malloc(sizeof(gitcore_repo));
    if (!repo) {
        set_error("Failed to allocate memory");
        return GITCORE_ERROR;
    }

    int error = git_repository_open(&repo->repo, path);
    if (error < 0) {
        set_error("Failed to open repository");
        free(repo);
        return GITCORE_ERROR;
    }

    *out = repo;
    return GITCORE_OK;
}

void gitcore_repo_free(gitcore_repo *repo) {
    if (repo) {
        if (repo->repo) {
            git_repository_free(repo->repo);
        }
        free(repo);
    }
}

int gitcore_clone(const char *url, const char *path, gitcore_repo **out) {
    gitcore_repo *repo = (gitcore_repo*)malloc(sizeof(gitcore_repo));
    if (!repo) {
        set_error("Failed to allocate memory");
        return GITCORE_ERROR;
    }

    git_clone_options opts = GIT_CLONE_OPTIONS_INIT;
    int error = git_clone(&repo->repo, url, path, &opts);
    if (error < 0) {
        set_error("Failed to clone repository");
        free(repo);
        return GITCORE_ERROR;
    }

    *out = repo;
    return GITCORE_OK;
}

const char* gitcore_repo_path(gitcore_repo *repo) {
    if (!repo || !repo->repo) {
        return NULL;
    }
    return git_repository_path(repo->repo);
}

int gitcore_list_branches(gitcore_repo *repo, gitcore_branch_list *out) {
    if (!repo || !repo->repo || !out) {
        set_error("Invalid arguments");
        return GITCORE_ERROR;
    }

    git_branch_iterator *iter;
    git_reference *ref;
    git_branch_t branch_type;
    int error;
    size_t count = 0;
    size_t capacity = 16;

    char **names = (char**)malloc(capacity * sizeof(char*));
    if (!names) {
        set_error("Failed to allocate memory");
        return GITCORE_ERROR;
    }

    error = git_branch_iterator_new(&iter, repo->repo, GIT_BRANCH_LOCAL);
    if (error < 0) {
        set_error("Failed to create branch iterator");
        free(names);
        return GITCORE_ERROR;
    }

    while ((error = git_branch_next(&ref, &branch_type, iter)) == 0) {
        const char *branch_name;
        if (git_branch_name(&branch_name, ref) == 0) {
            if (count >= capacity) {
                capacity *= 2;
                char **new_names = (char**)realloc(names, capacity * sizeof(char*));
                if (!new_names) {
                    set_error("Failed to reallocate memory");
                    git_reference_free(ref);
                    git_branch_iterator_free(iter);
                    for (size_t i = 0; i < count; i++) free(names[i]);
                    free(names);
                    return GITCORE_ERROR;
                }
                names = new_names;
            }
            names[count++] = strdup(branch_name);
        }
        git_reference_free(ref);
    }

    git_branch_iterator_free(iter);

    out->names = names;
    out->count = count;
    return GITCORE_OK;
}

void gitcore_branch_list_free(gitcore_branch_list *list) {
    if (list && list->names) {
        for (size_t i = 0; i < list->count; i++) {
            free(list->names[i]);
        }
        free(list->names);
        list->names = NULL;
        list->count = 0;
    }
}

int gitcore_create_branch(gitcore_repo *repo, const char *name, const char *target) {
    if (!repo || !repo->repo || !name) {
        set_error("Invalid arguments");
        return GITCORE_ERROR;
    }

    git_reference *head_ref = NULL;
    git_commit *commit = NULL;
    git_reference *branch_ref = NULL;
    int error;

    // Get HEAD commit if target is NULL
    if (!target) {
        error = git_repository_head(&head_ref, repo->repo);
        if (error < 0) {
            set_error("Failed to get HEAD");
            return GITCORE_ERROR;
        }

        git_oid oid;
        git_reference_name_to_id(&oid, repo->repo, git_reference_name(head_ref));
        error = git_commit_lookup(&commit, repo->repo, &oid);
        git_reference_free(head_ref);

        if (error < 0) {
            set_error("Failed to lookup commit");
            return GITCORE_ERROR;
        }
    }

    error = git_branch_create(&branch_ref, repo->repo, name, commit, 0);

    if (commit) git_commit_free(commit);
    if (branch_ref) git_reference_free(branch_ref);

    if (error < 0) {
        set_error("Failed to create branch");
        return GITCORE_ERROR;
    }

    return GITCORE_OK;
}

int gitcore_delete_branch(gitcore_repo *repo, const char *name) {
    if (!repo || !repo->repo || !name) {
        set_error("Invalid arguments");
        return GITCORE_ERROR;
    }

    git_reference *branch = NULL;
    int error = git_branch_lookup(&branch, repo->repo, name, GIT_BRANCH_LOCAL);
    if (error < 0) {
        set_error("Failed to lookup branch");
        return GITCORE_ERROR;
    }

    error = git_branch_delete(branch);
    git_reference_free(branch);

    if (error < 0) {
        set_error("Failed to delete branch");
        return GITCORE_ERROR;
    }

    return GITCORE_OK;
}

int gitcore_get_head_commit(gitcore_repo *repo, gitcore_commit_info *out) {
    if (!repo || !repo->repo || !out) {
        set_error("Invalid arguments");
        return GITCORE_ERROR;
    }

    git_reference *head = NULL;
    git_commit *commit = NULL;
    int error;

    error = git_repository_head(&head, repo->repo);
    if (error < 0) {
        set_error("Failed to get HEAD");
        return GITCORE_ERROR;
    }

    git_oid oid;
    git_reference_name_to_id(&oid, repo->repo, git_reference_name(head));
    error = git_commit_lookup(&commit, repo->repo, &oid);
    git_reference_free(head);

    if (error < 0) {
        set_error("Failed to lookup commit");
        return GITCORE_ERROR;
    }

    // Fill commit info
    git_oid_tostr(out->oid, sizeof(out->oid), git_commit_id(commit));

    const git_signature *author = git_commit_author(commit);
    out->author = strdup(author->name);
    out->email = strdup(author->email);
    out->message = strdup(git_commit_message(commit));
    out->timestamp = git_commit_time(commit);

    git_commit_free(commit);
    return GITCORE_OK;
}

void gitcore_commit_info_free(gitcore_commit_info *info) {
    if (info) {
        if (info->author) free(info->author);
        if (info->email) free(info->email);
        if (info->message) free(info->message);
        memset(info, 0, sizeof(gitcore_commit_info));
    }
}

int gitcore_list_commits(gitcore_repo *repo, const char *ref, int limit, gitcore_commit_list *out) {
    if (!repo || !repo->repo || !out) {
        set_error("Invalid arguments");
        return GITCORE_ERROR;
    }

    git_revwalk *walker = NULL;
    git_oid oid;
    int error;
    size_t count = 0;

    gitcore_commit_info *commits = (gitcore_commit_info*)malloc(limit * sizeof(gitcore_commit_info));
    if (!commits) {
        set_error("Failed to allocate memory");
        return GITCORE_ERROR;
    }

    error = git_revwalk_new(&walker, repo->repo);
    if (error < 0) {
        set_error("Failed to create revwalk");
        free(commits);
        return GITCORE_ERROR;
    }

    git_revwalk_sorting(walker, GIT_SORT_TIME);

    if (ref) {
        git_reference_name_to_id(&oid, repo->repo, ref);
        git_revwalk_push(walker, &oid);
    } else {
        git_revwalk_push_head(walker);
    }

    while (count < (size_t)limit && git_revwalk_next(&oid, walker) == 0) {
        git_commit *commit;
        if (git_commit_lookup(&commit, repo->repo, &oid) == 0) {
            git_oid_tostr(commits[count].oid, sizeof(commits[count].oid), &oid);

            const git_signature *author = git_commit_author(commit);
            commits[count].author = strdup(author->name);
            commits[count].email = strdup(author->email);
            commits[count].message = strdup(git_commit_message(commit));
            commits[count].timestamp = git_commit_time(commit);

            git_commit_free(commit);
            count++;
        }
    }

    git_revwalk_free(walker);

    out->commits = commits;
    out->count = count;
    return GITCORE_OK;
}

void gitcore_commit_list_free(gitcore_commit_list *list) {
    if (list && list->commits) {
        for (size_t i = 0; i < list->count; i++) {
            gitcore_commit_info_free(&list->commits[i]);
        }
        free(list->commits);
        list->commits = NULL;
        list->count = 0;
    }
}

int gitcore_list_files(gitcore_repo *repo, const char *ref, const char *path, gitcore_file_list *out) {
    // Simplified implementation - list files in tree
    set_error("Not implemented yet");
    return GITCORE_ERROR;
}

void gitcore_file_list_free(gitcore_file_list *list) {
    if (list && list->files) {
        for (size_t i = 0; i < list->count; i++) {
            if (list->files[i].path) free(list->files[i].path);
        }
        free(list->files);
        list->files = NULL;
        list->count = 0;
    }
}

int gitcore_get_file_content(gitcore_repo *repo, const char *ref, const char *path,
                              char **content, size_t *size) {
    // Simplified implementation
    set_error("Not implemented yet");
    return GITCORE_ERROR;
}

void gitcore_content_free(char *content) {
    if (content) {
        free(content);
    }
}

int gitcore_diff(gitcore_repo *repo, const char *old_ref, const char *new_ref,
                 char **patch, size_t *size) {
    // Simplified implementation
    set_error("Not implemented yet");
    return GITCORE_ERROR;
}

int gitcore_list_tags(gitcore_repo *repo, gitcore_tag_list *out) {
    // Similar to list_branches but for tags
    set_error("Not implemented yet");
    return GITCORE_ERROR;
}

void gitcore_tag_list_free(gitcore_tag_list *list) {
    if (list && list->names) {
        for (size_t i = 0; i < list->count; i++) {
            free(list->names[i]);
        }
        free(list->names);
        list->names = NULL;
        list->count = 0;
    }
}

int gitcore_create_tag(gitcore_repo *repo, const char *name, const char *target, const char *message) {
    set_error("Not implemented yet");
    return GITCORE_ERROR;
}
