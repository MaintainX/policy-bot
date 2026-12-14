# MaintainX fork of policy-bot

This fork exists to run [palantir/policy-bot#1363](https://github.com/palantir/policy-bot/pull/1363)
(`policy_from_default_branch`) before it is released upstream. It unblocks GitHub's native
stacked pull requests in MaintainX/maintainx ([BF-8653](https://linear.app/maintainx/issue/BF-8653)).

- `maintainx/v1.41.2`: upstream `v1.41.2` plus the two #1363 commits, cherry-picked, and a
  test-only import fix (`go-github/v89`, the version v1.41.2 vendors).
- `maintainx/v1.42.x`: upstream `develop` at `7e5f5f8a` (`v1.42.1` plus unreleased commits)
  plus the two #1363 commits and MaintainX release plumbing.
- `maintainx/v1.43.x`: upstream `v1.43.1` plus the `policy_from_default_branch` commit from
  #1363. Upstream [#1456](https://github.com/palantir/policy-bot/pull/1456) already covers the
  base-branch retarget re-evaluation that was the second #1363 commit.
- Tags `v*-mx.N` publish `policy-bot/policy-bot:<version>` to the tooling ECR
  (`154574718005.dkr.ecr.ca-central-1.amazonaws.com`) through
  `.github/workflows/maintainx-release.yml`, built with upstream's own toolchain (`godelw`).
  The ECR repo and push role live in atmos-infra (`stacks/catalog/apps-tooling/policy-bot.yaml`);
  only release tags can use the `Tooling` environment the role trusts.
- Deployed by [MaintainX/mx-policy-bot](https://github.com/MaintainX/mx-policy-bot).

Drop this fork once an upstream release includes #1363: point mx-policy-bot back at
`palantirtechnologies/policy-bot` and keep `policy_from_default_branch: true`.

## Dependabot

Keep the branch used to build the MaintainX image as the fork's default branch.
GitHub generates Dependabot alerts and security update PRs from the default branch.
Enable Dependabot security updates in the repository settings. The default branch's
`.github/dependabot.yml` configures version updates for GitHub Actions, Yarn, Go
modules, and the Dockerfile in `docker/`.
