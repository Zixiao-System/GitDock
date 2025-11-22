#!/bin/bash

# GitDock API Test Script
# This script demonstrates all API endpoints

BASE_URL="http://localhost:8080/api/v1"
TOKEN=""

echo "======================================"
echo "GitDock API Test Script"
echo "======================================"
echo ""

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Helper functions
print_section() {
    echo ""
    echo -e "${YELLOW}=== $1 ===${NC}"
    echo ""
}

print_success() {
    echo -e "${GREEN}✓ $1${NC}"
}

print_error() {
    echo -e "${RED}✗ $1${NC}"
}

# Test health endpoint
test_health() {
    print_section "Testing Health Endpoint"

    RESPONSE=$(curl -s -w "\n%{http_code}" $BASE_URL/../health)
    HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
    BODY=$(echo "$RESPONSE" | head -n-1)

    if [ "$HTTP_CODE" -eq 200 ]; then
        print_success "Health check passed"
        echo "$BODY" | jq .
    else
        print_error "Health check failed"
    fi
}

# Register user
test_register() {
    print_section "Registering New User"

    RESPONSE=$(curl -s -w "\n%{http_code}" -X POST $BASE_URL/auth/register \
        -H "Content-Type: application/json" \
        -d '{
            "username": "testuser",
            "email": "test@example.com",
            "password": "secure_password123",
            "full_name": "Test User"
        }')

    HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
    BODY=$(echo "$RESPONSE" | head -n-1)

    if [ "$HTTP_CODE" -eq 201 ]; then
        print_success "User registered successfully"
        echo "$BODY" | jq .
        TOKEN=$(echo "$BODY" | jq -r .token)
    else
        print_error "User registration failed (might already exist)"
        echo "$BODY" | jq .
    fi
}

# Login
test_login() {
    print_section "Login"

    RESPONSE=$(curl -s -w "\n%{http_code}" -X POST $BASE_URL/auth/login \
        -H "Content-Type: application/json" \
        -d '{
            "username": "testuser",
            "password": "secure_password123"
        }')

    HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
    BODY=$(echo "$RESPONSE" | head -n-1)

    if [ "$HTTP_CODE" -eq 200 ]; then
        print_success "Login successful"
        echo "$BODY" | jq .
        TOKEN=$(echo "$BODY" | jq -r .token)
        echo ""
        echo "Token: $TOKEN"
    else
        print_error "Login failed"
        echo "$BODY" | jq .
    fi
}

# Get current user
test_current_user() {
    print_section "Get Current User"

    RESPONSE=$(curl -s -w "\n%{http_code}" -X GET $BASE_URL/users/me \
        -H "Authorization: Bearer $TOKEN")

    HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
    BODY=$(echo "$RESPONSE" | head -n-1)

    if [ "$HTTP_CODE" -eq 200 ]; then
        print_success "Got current user info"
        echo "$BODY" | jq .
    else
        print_error "Failed to get user info"
        echo "$BODY" | jq .
    fi
}

# Create repository
test_create_repo() {
    print_section "Create Repository"

    RESPONSE=$(curl -s -w "\n%{http_code}" -X POST $BASE_URL/repositories \
        -H "Authorization: Bearer $TOKEN" \
        -H "Content-Type: application/json" \
        -d '{
            "name": "test-repo",
            "description": "Test repository for API testing",
            "is_private": false
        }')

    HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
    BODY=$(echo "$RESPONSE" | head -n-1)

    if [ "$HTTP_CODE" -eq 201 ]; then
        print_success "Repository created"
        echo "$BODY" | jq .
        REPO_ID=$(echo "$BODY" | jq -r .id)
    else
        print_error "Failed to create repository"
        echo "$BODY" | jq .
    fi
}

# List repositories
test_list_repos() {
    print_section "List Repositories"

    RESPONSE=$(curl -s -w "\n%{http_code}" -X GET "$BASE_URL/repositories?limit=10&offset=0" \
        -H "Authorization: Bearer $TOKEN")

    HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
    BODY=$(echo "$RESPONSE" | head -n-1)

    if [ "$HTTP_CODE" -eq 200 ]; then
        print_success "Got repositories list"
        echo "$BODY" | jq .
    else
        print_error "Failed to list repositories"
        echo "$BODY" | jq .
    fi
}

# Create issue
test_create_issue() {
    print_section "Create Issue"

    if [ -z "$REPO_ID" ]; then
        print_error "Repository ID not set, skipping issue creation"
        return
    fi

    RESPONSE=$(curl -s -w "\n%{http_code}" -X POST $BASE_URL/issues \
        -H "Authorization: Bearer $TOKEN" \
        -H "Content-Type: application/json" \
        -d "{
            \"repository_id\": $REPO_ID,
            \"title\": \"Test Issue\",
            \"description\": \"This is a test issue created via API\",
            \"priority\": \"high\",
            \"labels\": [\"bug\", \"test\"]
        }")

    HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
    BODY=$(echo "$RESPONSE" | head -n-1)

    if [ "$HTTP_CODE" -eq 201 ]; then
        print_success "Issue created"
        echo "$BODY" | jq .
        ISSUE_ID=$(echo "$BODY" | jq -r .id)
    else
        print_error "Failed to create issue"
        echo "$BODY" | jq .
    fi
}

# List issues
test_list_issues() {
    print_section "List Issues"

    if [ -z "$REPO_ID" ]; then
        print_error "Repository ID not set, skipping"
        return
    fi

    RESPONSE=$(curl -s -w "\n%{http_code}" -X GET "$BASE_URL/issues/repository/$REPO_ID?limit=10" \
        -H "Authorization: Bearer $TOKEN")

    HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
    BODY=$(echo "$RESPONSE" | head -n-1)

    if [ "$HTTP_CODE" -eq 200 ]; then
        print_success "Got issues list"
        echo "$BODY" | jq .
    else
        print_error "Failed to list issues"
        echo "$BODY" | jq .
    fi
}

# Create issue comment
test_create_comment() {
    print_section "Create Issue Comment"

    if [ -z "$ISSUE_ID" ]; then
        print_error "Issue ID not set, skipping"
        return
    fi

    RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/issues/$ISSUE_ID/comments" \
        -H "Authorization: Bearer $TOKEN" \
        -H "Content-Type: application/json" \
        -d '{
            "content": "This is a test comment on the issue"
        }')

    HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
    BODY=$(echo "$RESPONSE" | head -n-1)

    if [ "$HTTP_CODE" -eq 201 ]; then
        print_success "Comment created"
        echo "$BODY" | jq .
    else
        print_error "Failed to create comment"
        echo "$BODY" | jq .
    fi
}

# Create CI job
test_create_ci_job() {
    print_section "Create CI Job"

    if [ -z "$REPO_ID" ]; then
        print_error "Repository ID not set, skipping"
        return
    fi

    RESPONSE=$(curl -s -w "\n%{http_code}" -X POST $BASE_URL/ci/jobs \
        -H "Authorization: Bearer $TOKEN" \
        -H "Content-Type: application/json" \
        -d "{
            \"repository_id\": $REPO_ID,
            \"ref\": \"main\",
            \"commit_sha\": \"abc123def456\",
            \"config\": \"steps:\\n  - run: make build\\n  - run: make test\"
        }")

    HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
    BODY=$(echo "$RESPONSE" | head -n-1)

    if [ "$HTTP_CODE" -eq 201 ]; then
        print_success "CI job created"
        echo "$BODY" | jq .
        JOB_ID=$(echo "$BODY" | jq -r .id)
    else
        print_error "Failed to create CI job"
        echo "$BODY" | jq .
    fi
}

# List CI jobs
test_list_ci_jobs() {
    print_section "List CI Jobs"

    if [ -z "$REPO_ID" ]; then
        print_error "Repository ID not set, skipping"
        return
    fi

    RESPONSE=$(curl -s -w "\n%{http_code}" -X GET "$BASE_URL/ci/repository/$REPO_ID/jobs?limit=10" \
        -H "Authorization: Bearer $TOKEN")

    HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
    BODY=$(echo "$RESPONSE" | head -n-1)

    if [ "$HTTP_CODE" -eq 200 ]; then
        print_success "Got CI jobs list"
        echo "$BODY" | jq .
    else
        print_error "Failed to list CI jobs"
        echo "$BODY" | jq .
    fi
}

# Main execution
main() {
    # Check if jq is installed
    if ! command -v jq &> /dev/null; then
        echo "Error: jq is required but not installed"
        echo "Install with: sudo apt-get install jq"
        exit 1
    fi

    # Run tests
    test_health
    test_register
    test_login
    test_current_user
    test_create_repo
    test_list_repos
    test_create_issue
    test_list_issues
    test_create_comment
    test_create_ci_job
    test_list_ci_jobs

    echo ""
    print_section "Test Summary"
    echo "All API tests completed!"
    echo "Token saved: $TOKEN"
    echo "Repository ID: $REPO_ID"
    echo "Issue ID: $ISSUE_ID"
    echo "CI Job ID: $JOB_ID"
}

# Run main function
main
