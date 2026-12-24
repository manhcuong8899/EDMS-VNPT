-- EDMS đợt 1: lược đồ khởi tạo
create table app_role(code varchar(40) primary key, name varchar(200) not null);
create table role_permission(role_code varchar(40) not null references app_role on delete cascade, permission varchar(60) not null, primary key(role_code, permission));
create table app_user(
  id bigint generated always as identity primary key,
  username varchar(100) not null, full_name varchar(200) not null, email varchar(200),
  user_type varchar(10) not null check(user_type in ('INTERNAL','PARTNER')),
  org_unit varchar(200), password_hash varchar(200) not null, active boolean not null default true,
  failed_count int not null default 0, locked boolean not null default false,
  must_change_password boolean not null default true, created_at timestamptz not null default now());
create unique index ux_user_username on app_user(lower(username));
create table user_role(user_id bigint not null references app_user on delete cascade, role_code varchar(40) not null references app_role, primary key(user_id, role_code));
create table user_session(token_hash char(64) primary key, user_id bigint not null references app_user, created_at timestamptz not null default now(), last_seen_at timestamptz not null default now(), ip varchar(64), user_agent varchar(300));
create index ix_session_user on user_session(user_id);
create table otp_challenge(id uuid primary key, user_id bigint not null references app_user, code_hash char(64) not null, expires_at timestamptz not null, attempts int not null default 0);

create table setting(key varchar(80) primary key, value varchar(1000) not null, description varchar(400) not null, group_name varchar(80) not null, value_type varchar(10) not null, updated_at timestamptz, updated_by bigint references app_user);
create table catalog_item(
  id bigint generated always as identity primary key, type varchar(30) not null, code varchar(50) not null, name varchar(300) not null,
  parent_id bigint references catalog_item, active boolean not null default true, sort_no int not null default 0, attrs jsonb not null default '{}', unique(type, code));
create table holiday(day date primary key, name varchar(200) not null, working boolean not null default false);
create table structure_template(id bigint generated always as identity primary key, code varchar(50) not null unique, name varchar(200) not null, tree jsonb not null, active boolean not null default true);
create table sequence_counter(key varchar(200) primary key, value bigint not null);

create table process(id bigint generated always as identity primary key, code varchar(50) not null unique, name varchar(200) not null,
  status varchar(10) not null default 'DRAFT' check(status in ('DRAFT','ACTIVE','INACTIVE')), resubmit_from varchar(20) not null default 'RETURNED_STEP' check(resubmit_from in ('RETURNED_STEP','START')));
create table process_step(id bigint generated always as identity primary key, process_id bigint not null references process on delete cascade, seq int not null, name varchar(200) not null,
  assignee_role varchar(20), assignee_user_id bigint references app_user, mode varchar(5) not null default 'ANY' check(mode in ('ANY','ALL')), due_days int not null check(due_days > 0), unique(process_id, seq),
  check((assignee_role is null) <> (assignee_user_id is null)));

create table project(id bigint generated always as identity primary key, code varchar(50) not null unique, name varchar(300) not null, description varchar(2000),
  status varchar(15) not null default 'ACTIVE' check(status in ('PREPARING','ACTIVE','PAUSED','CLOSED')), default_process_id bigint references process,
  comments_enabled boolean not null default true, require_ack boolean not null default true, created_by bigint not null references app_user, created_at timestamptz not null default now());
create table project_member(project_id bigint not null references project on delete cascade, user_id bigint not null references app_user, role varchar(20) not null check(role in ('MANAGER','AUTHOR','REVIEWER','APPROVER','ISSUER','VIEWER')), primary key(project_id, user_id, role));
create index ix_member_user on project_member(user_id);
create table folder(id bigint generated always as identity primary key, project_id bigint not null references project, parent_id bigint references folder, name varchar(200) not null, sort_no int not null default 0, inherit_acl boolean not null default true, deleted_at timestamptz);
create index ix_folder_project on folder(project_id);
create table folder_acl(id bigint generated always as identity primary key, folder_id bigint not null references folder on delete cascade, principal_type varchar(5) not null check(principal_type in ('USER','ROLE')), principal varchar(40) not null, level varchar(10) not null check(level in ('NONE','VIEW','COMMENT','EDIT','MANAGE')), unique(folder_id, principal_type, principal));

create table stored_file(id bigint generated always as identity primary key, storage_key varchar(200) not null unique, file_name varchar(300) not null, ext varchar(20) not null, content_type varchar(150) not null, size bigint not null, sha256 char(64) not null, scan_status varchar(15) not null, created_by bigint not null references app_user, created_at timestamptz not null default now());
create table upload_session(id uuid primary key, user_id bigint not null references app_user, file_name varchar(300) not null, size bigint not null, chunk_size int not null, created_at timestamptz not null default now(), completed_file_id bigint references stored_file);
create table upload_chunk(upload_id uuid not null references upload_session on delete cascade, idx int not null, size int not null, primary key(upload_id, idx));
create table rendition(file_id bigint primary key references stored_file, status varchar(12) not null check(status in ('PENDING','RUNNING','SUBMITTED','READY','FAILED','UNSUPPORTED')), kind varchar(10), storage_key varchar(200), page_count int, converter varchar(20), external_job_id varchar(200), attempts int not null default 0, error varchar(1000), next_attempt_at timestamptz not null default now(), updated_at timestamptz not null default now());
create index ix_rendition_queue on rendition(status, next_attempt_at);

create table dossier(id bigint generated always as identity primary key, project_id bigint not null references project, folder_id bigint not null references folder, code varchar(150) not null unique, name varchar(300) not null, description varchar(2000),
  type_code varchar(50) not null, stage_code varchar(50) not null, discipline_code varchar(50) not null,
  status varchar(20) not null default 'DRAFT' check(status in ('DRAFT','IN_REVIEW','RETURNED','WAIT_ISSUE','ISSUED','REVOKED')), revision int not null default 0, ever_issued boolean not null default false, revision_reason varchar(1000),
  author_id bigint not null references app_user, process_id bigint references process, created_at timestamptz not null default now(), updated_at timestamptz not null default now(), deleted_at timestamptz, deleted_by bigint references app_user);
create index ix_dossier_folder on dossier(folder_id);
create index ix_dossier_project on dossier(project_id, status);
create table document(id bigint generated always as identity primary key, dossier_id bigint not null references dossier, code varchar(180) not null unique, name varchar(300) not null, doc_type_code varchar(50) not null, current_version_id bigint, locked_by bigint references app_user, locked_at timestamptz, created_at timestamptz not null default now(), deleted_at timestamptz, deleted_by bigint references app_user);
create index ix_document_dossier on document(dossier_id);
create table document_version(id bigint generated always as identity primary key, document_id bigint not null references document, version_no int not null, revision int not null, file_id bigint not null references stored_file, note varchar(1000), created_by bigint not null references app_user, created_at timestamptz not null default now(), unique(document_id, version_no));
alter table document add foreign key(current_version_id) references document_version;

create table submission(id bigint generated always as identity primary key, dossier_id bigint not null references dossier, round_no int not null, process_id bigint not null references process, purpose_code varchar(50) not null, note varchar(2000), status varchar(12) not null default 'RUNNING' check(status in ('RUNNING','RETURNED','APPROVED','WITHDRAWN')), current_seq int not null, submitted_by bigint not null references app_user, submitted_at timestamptz not null default now(), finished_at timestamptz, unique(dossier_id, round_no));
create unique index ux_submission_running on submission(dossier_id) where status = 'RUNNING';
create table submission_document(submission_id bigint not null references submission on delete cascade, document_version_id bigint not null references document_version, primary key(submission_id, document_version_id));
create table task(id bigint generated always as identity primary key, submission_id bigint not null references submission, seq int not null, step_name varchar(200) not null, mode varchar(5) not null, assignee_id bigint not null references app_user, original_assignee_id bigint not null references app_user, status varchar(10) not null default 'OPEN' check(status in ('OPEN','DONE','CANCELLED')), decision varchar(12) check(decision in ('PASS','PASS_NOTE','RETURN')), comment varchar(2000), due_at date not null, created_at timestamptz not null default now(), done_at timestamptz, reminded_at timestamptz);
create index ix_task_assignee on task(assignee_id, status);
create index ix_task_submission on task(submission_id);
create table delegation(id bigint generated always as identity primary key, from_user bigint not null references app_user, to_user bigint not null references app_user, start_date date not null, end_date date not null, reason varchar(500), cancelled boolean not null default false, check(end_date >= start_date), check(from_user <> to_user));

create table doc_comment(id bigint generated always as identity primary key, document_id bigint not null references document, version_id bigint not null references document_version, parent_id bigint references doc_comment, kind varchar(12) not null, content varchar(4000) not null, quote varchar(2000), visibility varchar(10) not null check(visibility in ('INTERNAL','GROUP','ALL')), status varchar(10) not null default 'OPEN' check(status in ('OPEN','ANSWERED','CLOSED')), author_id bigint not null references app_user, assignee_id bigint references app_user, due_date date, created_at timestamptz not null default now(), updated_at timestamptz, closed_by bigint references app_user, closed_at timestamptz, deleted_at timestamptz);
create index ix_comment_document on doc_comment(document_id);
create index ix_comment_parent on doc_comment(parent_id);
create table comment_position(comment_id bigint not null references doc_comment on delete cascade, version_id bigint not null references document_version, anchor jsonb not null, needs_confirm boolean not null default false, primary key(comment_id, version_id));
create table comment_audience(comment_id bigint not null references doc_comment on delete cascade, user_id bigint not null references app_user, primary key(comment_id, user_id));
create table comment_mention(comment_id bigint not null references doc_comment on delete cascade, user_id bigint not null references app_user, primary key(comment_id, user_id));
create table comment_attachment(comment_id bigint not null references doc_comment on delete cascade, file_id bigint not null references stored_file, primary key(comment_id, file_id));
create table viewing(document_id bigint not null references document, user_id bigint not null references app_user, seen_at timestamptz not null default now(), primary key(document_id, user_id));

create table opinion(id bigint generated always as identity primary key, dossier_id bigint not null references dossier, submission_id bigint not null references submission, document_version_id bigint references document_version, severity varchar(10) not null check(severity in ('MUST_FIX','NOTE')), content varchar(4000) not null, anchor jsonb, status varchar(10) not null default 'OPEN' check(status in ('OPEN','ANSWERED','CLOSED')), created_by bigint not null references app_user, created_at timestamptz not null default now(), response varchar(4000), responded_by bigint references app_user, responded_at timestamptz, closed_by bigint references app_user, closed_at timestamptz, source_comment_id bigint unique references doc_comment);
create index ix_opinion_dossier on opinion(dossier_id, status);

create table issue(id bigint generated always as identity primary key, number varchar(100) unique, dossier_id bigint not null references dossier, project_id bigint not null references project, submission_id bigint not null references submission, revision int not null, purpose_code varchar(50) not null, note varchar(2000), status varchar(12) not null check(status in ('SCHEDULED','PROCESSING','EFFECTIVE','SUPERSEDED','REVOKED','CANCELLED')), created_by bigint not null references app_user, created_at timestamptz not null default now(), scheduled_at timestamptz, issued_at timestamptz, revoked_reason varchar(1000), error varchar(1000));
create unique index ux_issue_effective on issue(dossier_id) where status = 'EFFECTIVE';
create unique index ux_issue_pending on issue(dossier_id) where status in ('SCHEDULED','PROCESSING');
create table issue_document(issue_id bigint not null references issue on delete cascade, document_version_id bigint not null references document_version, stamped_key varchar(200), primary key(issue_id, document_version_id));
create table issue_recipient(issue_id bigint not null references issue on delete cascade, user_id bigint not null references app_user, viewed_at timestamptz, acked_at timestamptz, reminded_at timestamptz, primary key(issue_id, user_id));
create index ix_recipient_user on issue_recipient(user_id);

create table notification(id bigint generated always as identity primary key, user_id bigint not null references app_user, title varchar(300) not null, body varchar(1000), link varchar(300), created_at timestamptz not null default now(), read_at timestamptz);
create index ix_notification_user on notification(user_id, read_at, created_at desc);

create table audit_log(id bigint generated always as identity primary key, at timestamptz not null default now(), user_id bigint, username varchar(100), action varchar(60) not null, object_type varchar(40), object_id varchar(60), project_id bigint, detail jsonb not null default '{}', ip varchar(64));
create index ix_audit_at on audit_log(at desc);
create index ix_audit_object on audit_log(object_type, object_id);
create function audit_chan_sua_xoa() returns trigger language plpgsql as $$ begin raise exception 'Nhật ký thao tác chỉ được ghi thêm'; end $$;
create trigger audit_bat_bien before update or delete on audit_log for each row execute function audit_chan_sua_xoa();
create trigger audit_khong_truncate before truncate on audit_log for each statement execute function audit_chan_sua_xoa();
