# github-projects

![goreleaser](https://github.com/attachmentgenie/github-projects/workflows/goreleaser/badge.svg)

review your projects and open tickets

## install

### os x

    brew tap attachmentgenie/tap
    brew install attachmentgenie/tap/github-projects

## usage

Set `GITHUB_TOKEN` or pass a token with `--token`. Choose one account to review:

    github-projects --user octocat
    github-projects --org octo-org

Use `-o` or `--org` to list organization repositories visible to the token.
With neither option, the user defaults to `attachmentgenie`.
