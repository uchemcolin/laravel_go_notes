package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_07_103739_create_notes_table", Run: createNotesTable},
	{Name: "2026_12_08_074312_create_personal_access_tokens_table", Run: createPersonalAccessTokensTable},
	{Name: "2026_12_08_074949_add_api_token_to_users_table", Run: addAPITokenToUsersTable},
	{Name: "2026_12_08_080920_add_file_path_to_notes_table", Run: addFilePathToNotesTable},
}
