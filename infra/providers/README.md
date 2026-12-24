This stack uses Deployments, which run a drift check every day. Merges aren't deployed and pull requests
don't get previews. You can `up` it locally, or deploy (or refresh) it in the UI:

https://app.pulumi.com/pulumi/pulumi-provider-repos/production

Deployments run as the service principal `pulumi-provider-repos-production`, which can only write this stack. It's
defined in [pulumi/team-management](https://github.com/pulumi/team-management)'s `pulumi-cloud-access`.

It authenticates as a GitHub App (`app_id` and `app_private_key` in `Pulumi.production.yaml`).

## Required reviews

To opt a repository into requiring an approving review, add it to `reviewRequiredProviders` in `index.ts`.
Before adding one, check that its bot PRs will still auto-merge (see below).

## Auto-merge

Bot PRs in provider repos merge on their own once the `Sentinel` check passes.
In repos that require a review, auto-merge also waits for an approval:

- `update-workflows.yml` in ci-mgmt approves the workflow-update PRs it opens with `automerge: true`.
- `pulumi-renovate-approve` approves Renovate PRs.

Any other bot that opens auto-merging PRs in such a repo needs its own approver, or its PRs wait for a human.
