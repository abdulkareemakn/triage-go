package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000003_add_role_to_users_table", Run: addRoleToUsersTable},
	{Name: "0001_01_01_000004_create_signals_table", Run: createSignalsTable},
	{Name: "0001_01_01_000005_create_candidates_table", Run: createCandidatesTable},
	{Name: "0001_01_01_000006_create_issues_table", Run: createIssuesTable},
	{Name: "0001_01_01_000007_create_audits_and_quarantines_tables", Run: createAuditsAndQuarantinesTables},
}
