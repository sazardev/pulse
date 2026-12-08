package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_07_150000_create_teams_table", Run: createTeamsTable},
	{Name: "2026_12_07_150001_create_team_members_table", Run: createTeamMembersTable},
	{Name: "2026_12_07_153536_create_incidents_table", Run: createIncidentsTable},
	{Name: "2026_12_07_153542_create_comments_table", Run: createCommentsTable},
	{Name: "2026_12_07_165746_create_invitations_table", Run: createInvitationsTable},
	{Name: "2026_12_07_165800_create_activities_table", Run: createActivitiesTable},
	{Name: "2026_12_07_165813_create_user_notifications_table", Run: createUserNotificationsTable},
	{Name: "2026_12_07_165822_create_api_tokens_table", Run: createApiTokensTable},
	{Name: "2026_12_07_170000_create_feature_table", Run: createFeatureTable},
	{Name: "2026_12_07_153548_create_workflow_tables", Run: createWorkflowTables},
	{Name: "2026_12_07_174456_add_profile_fields_to_users_table", Run: addProfileFieldsToUsersTable},
	{Name: "2026_12_07_174501_add_category_to_incidents_table", Run: addCategoryToIncidentsTable},
	{Name: "2026_12_07_182940_create_conversations_table", Run: createConversationsTable},
	{Name: "2026_12_07_182944_create_conversation_members_table", Run: createConversationMembersTable},
	{Name: "2026_12_07_182948_create_messages_table", Run: createMessagesTable},
	{Name: "2026_12_07_182952_create_message_reactions_table", Run: createMessageReactionsTable},
	{Name: "2026_12_07_185604_add_search_and_escalation_to_incidents_table", Run: addSearchAndEscalationToIncidentsTable},
	{Name: "2026_12_07_193922_add_social_login_to_users_table", Run: addSocialLoginToUsersTable},
	{Name: "2026_12_08_011526_create_incident_watchers_table", Run: createIncidentWatchersTable},
	{Name: "2026_12_08_011530_create_attachments_table", Run: createAttachmentsTable},
	{Name: "2026_12_08_021704_create_incident_tags_table", Run: createIncidentTagsTable},
	{Name: "2026_12_08_050015_add_team_to_activities_table", Run: addTeamToActivitiesTable},
	{Name: "2026_12_08_053630_add_notification_preferences_to_users_table", Run: addNotificationPreferencesToUsersTable},
	{Name: "2026_12_08_055210_add_postmortem_and_duplicate_to_incidents_table", Run: addPostmortemAndDuplicateToIncidentsTable},
	{Name: "2026_12_08_141747_add_sla_index_to_incidents_table", Run: addSlaIndexToIncidentsTable},
}
