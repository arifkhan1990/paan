package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000010_create_academic_registry_tables", Run: createAcademicRegistryTables},
	{Name: "0001_01_01_000011_create_rbac_tables", Run: createRBACTables},
	{Name: "0001_01_01_000012_create_membership_tables", Run: createMembershipTables},
	{Name: "0001_01_01_000013_alter_users_add_suspended_at", Run: alterUsersAddSuspendedAt},
	{Name: "0001_01_01_000014_create_profile_tables", Run: createProfileTables},
	{Name: "0001_01_01_000015_create_community_tables", Run: createCommunityTables},
	{Name: "0001_01_01_000016_create_career_tables", Run: createCareerTables},
	{Name: "0001_01_01_000017_create_mentorship_tables", Run: createMentorshipTables},
	{Name: "0001_01_01_000018_create_chapter_tables", Run: createChapterTables},
	{Name: "0001_01_01_000019_create_event_tables", Run: createEventTables},
	{Name: "0001_01_01_000020_create_finance_tables", Run: createFinanceTables},
	{Name: "0001_01_01_000021_create_fundraising_tables", Run: createFundraisingTables},
	{Name: "0001_01_01_000022_create_governance_tables", Run: createGovernanceTables},
	{Name: "0001_01_01_000023_create_cms_tables", Run: createCMSTables},
	{Name: "0001_01_01_000024_create_notification_tables", Run: createNotificationTables},
	{Name: "0001_01_01_000025_create_recognition_admin_tables", Run: createRecognitionAdminTables},
	{Name: "0001_01_01_000026_create_contact_tables", Run: createContactTables},
	{Name: "0001_01_01_000027_create_account_lifecycle_tables", Run: createAccountLifecycleTables},
	{Name: "0001_01_01_000028_remove_legacy_gallery_svg", Run: removeLegacyGallerySVG},
	{Name: "0001_01_01_000029_alter_users_add_mfa_last_used_step", Run: createMfaReplayGuard},
	{Name: "0001_01_01_000035_remove_seed_gallery_jpegs", Run: removeSeedGalleryJPEGs},
}
