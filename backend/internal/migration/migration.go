package migration

import (
	"fmt"

	"github.com/hageruto/kurobasu/config"
	"github.com/hageruto/kurobasu/models"
)

// RunMigrations executes all database migrations
// This function performs database schema setup in two stages:
// 1. GORM AutoMigrate: Automatically creates tables from Go struct definitions
//   - Reads struct tags (primaryKey, column, not null, etc.) and generates CREATE TABLE SQL
//   - Adds appropriate column types, constraints, and indexes based on struct field definitions
//   - Example: Category{} struct -> CREATE TABLE categories (category_id BIGINT PRIMARY KEY, ...)
//
// 2. Raw SQL Foreign Keys: Manually defines relationships between tables using ALTER TABLE
//   - GORM AutoMigrate doesn't create FK constraints by default
//   - Using raw SQL gives us explicit control over constraint names and ON DELETE CASCADE behavior
//   - ON DELETE CASCADE: If parent row deleted, all child rows are automatically deleted too
func RunMigrations() error {
	if err := renameLegacyAuthUIDColumn(); err != nil {
		return err
	}
	if err := migrateAdImagesTermTarget(); err != nil {
		return err
	}

	// Create tables using GORM's AutoMigrate feature
	// AutoMigrate idempotently creates tables (doesn't fail if tables already exist)
	// Tables are created in the order listed here (parent tables first to avoid FK issues)
	err := config.DB.AutoMigrate(
		&models.Category{},
		&models.Subject{},
		&models.Offering{},
		&models.Meeting{},
		&models.UserReview{},
		&models.User{},
		&models.Timetable{},
		&models.TimetableItem{},
		&models.AdImage{},
		&models.SiteSettings{},
		&models.OfferingRating{},
		&models.OfferingTagVote{},
	)
	if err != nil {
		return err
	}

	if err := syncUICategories(); err != nil {
		return err
	}
	if err := ensureDefaultSiteSettings(); err != nil {
		return err
	}
	if err := ensureSemesterTermConstraints(); err != nil {
		return err
	}

	// Ensure `role` column exists on users table for existing databases
	// This is idempotent: `IF NOT EXISTS` prevents errors when the column already exists
	if err := config.DB.Exec(`ALTER TABLE users ADD COLUMN IF NOT EXISTS role varchar(20) NOT NULL DEFAULT 'user'`).Error; err != nil {
		return fmt.Errorf("failed adding role column to users: %w", err)
	}
	if err := config.DB.Exec(`ALTER TABLE users ADD COLUMN IF NOT EXISTS email text`).Error; err != nil {
		return fmt.Errorf("failed adding email column to users: %w", err)
	}

	// user_reviews: pros/cons を type 列（pros/cons/others）に置き換えたため、
	// 過去に追加された pros/cons 列が残っていれば破棄する
	if err := config.DB.Exec(`ALTER TABLE user_reviews DROP COLUMN IF EXISTS pros`).Error; err != nil {
		return fmt.Errorf("failed dropping pros column from user_reviews: %w", err)
	}
	if err := config.DB.Exec(`ALTER TABLE user_reviews DROP COLUMN IF EXISTS cons`).Error; err != nil {
		return fmt.Errorf("failed dropping cons column from user_reviews: %w", err)
	}
	if err := config.DB.Exec(`ALTER TABLE user_reviews ALTER COLUMN user_id DROP NOT NULL`).Error; err != nil {
		return fmt.Errorf("failed allowing anonymous user reviews: %w", err)
	}

	// meetings: 集中講義/時間割外（曜日・時限が定まらない授業）にも講義室情報を
	// 持たせられるよう、day/period を NULL 許容にする。NULLはCHECK制約
	// (day>=1 AND day<=7 等)を素通りするので制約自体はそのままでよい。
	if err := config.DB.Exec(`ALTER TABLE meetings ALTER COLUMN day DROP NOT NULL`).Error; err != nil {
		return fmt.Errorf("failed allowing null day on meetings: %w", err)
	}
	if err := config.DB.Exec(`ALTER TABLE meetings ALTER COLUMN period DROP NOT NULL`).Error; err != nil {
		return fmt.Errorf("failed allowing null period on meetings: %w", err)
	}

	// Add foreign key constraints using raw SQL
	// Foreign Keys define relationships between tables and enforce referential integrity
	// Why use raw SQL instead of GORM tags?
	// - GORM's AutoMigrate doesn't automatically add FK constraints
	// - Raw SQL gives us explicit control over constraint names and ON DELETE CASCADE
	// - Constraint naming convention: fk_<child_table>_<parent_table> for clarity
	// - ON DELETE CASCADE behavior: When a parent row is deleted, all related child rows are also deleted
	//   Example: If Category (parent) is deleted, all Subjects (children) referencing it are deleted

	// Subject -> Category relationship
	// One Category can have many Subjects
	// If a Category is deleted, all its Subjects are automatically deleted
	// business logic: Sciences category deleted -> Physics subject is deleted
	if err := addConstraintIfNotExists(
		"subjects",
		"fk_subjects_category",
		`ALTER TABLE subjects
		 ADD CONSTRAINT fk_subjects_category
		 FOREIGN KEY (category_id) REFERENCES categories(category_id) ON DELETE CASCADE`,
	); err != nil {
		return err
	}

	// Offering -> Subject relationship
	// One Subject can have many Offerings (different semesters/instructors of same subject)
	// If a Subject is deleted, all Offerings for that Subject are automatically deleted
	// Example: deleting a subject deletes every offering for that subject.
	if err := addConstraintIfNotExists(
		"offerings",
		"fk_offerings_subject",
		`ALTER TABLE offerings
		 ADD CONSTRAINT fk_offerings_subject
		 FOREIGN KEY (subject_id) REFERENCES subjects(subject_id) ON DELETE CASCADE`,
	); err != nil {
		return err
	}

	// Meeting -> Offering relationship
	// One Offering can have many Meetings (lectures, labs, etc. for that offering)
	// If an Offering is deleted, all its Meetings are automatically deleted
	// Example: deleting an offering deletes all class meetings for that offering.
	if err := addConstraintIfNotExists(
		"meetings",
		"fk_meetings_offering",
		`ALTER TABLE meetings
		 ADD CONSTRAINT fk_meetings_offering
		 FOREIGN KEY (offering_id) REFERENCES offerings(offering_id) ON DELETE CASCADE`,
	); err != nil {
		return err
	}

	// UserReview -> Offering relationship
	// One Offering can have many UserReviews (students' comments about a course)
	// If an Offering is deleted, all related UserReviews are automatically deleted
	if err := addConstraintIfNotExists(
		"user_reviews",
		"fk_user_reviews_offering",
		`ALTER TABLE user_reviews
		 ADD CONSTRAINT fk_user_reviews_offering
		 FOREIGN KEY (offering_id) REFERENCES offerings(offering_id) ON DELETE CASCADE`,
	); err != nil {
		return err
	}

	// UserReview -> User relationship
	// One User can have many UserReviews
	if err := addConstraintIfNotExists(
		"user_reviews",
		"fk_user_reviews_user",
		`ALTER TABLE user_reviews
		 ADD CONSTRAINT fk_user_reviews_user
		 FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE`,
	); err != nil {
		return err
	}

	// Timetable -> User relationship
	// One User can have many Timetables (personal course schedules)
	// If a User is deleted, all their Timetables are automatically deleted
	// Example: User account deleted -> Student's custom course schedule is deleted
	if err := addConstraintIfNotExists(
		"timetables",
		"fk_timetables_user",
		`ALTER TABLE timetables
		 ADD CONSTRAINT fk_timetables_user
		 FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE`,
	); err != nil {
		return err
	}

	// TimetableItem -> Timetable relationship
	// One Timetable can have many TimetableItems (individual courses in the schedule)
	// If a Timetable is deleted, all its Items are automatically deleted
	// Example: Student's schedule deleted -> All courses in that schedule are deleted
	if err := addConstraintIfNotExists(
		"timetable_items",
		"fk_timetable_items_timetable",
		`ALTER TABLE timetable_items
		 ADD CONSTRAINT fk_timetable_items_timetable
		 FOREIGN KEY (timetable_id) REFERENCES timetables(timetable_id) ON DELETE CASCADE`,
	); err != nil {
		return err
	}

	// TimetableItem -> Offering relationship
	// One Offering can appear in many TimetableItems (multiple students add same course to schedule)
	// Unlike previous relationships, deleting an Offering does NOT delete TimetableItems
	// (A TimetableItem is a "reference" to an offering, not owned by it)
	// Example: deleting an offering can leave stale timetable item references.
	if err := addConstraintIfNotExists(
		"timetable_items",
		"fk_timetable_items_offering",
		`ALTER TABLE timetable_items
		 ADD CONSTRAINT fk_timetable_items_offering
		 FOREIGN KEY (offering_id) REFERENCES offerings(offering_id) ON DELETE CASCADE`,
	); err != nil {
		return err
	}

	// OfferingRating -> Offering relationship
	// One Offering can have many recommendation ratings.
	// If the Offering is deleted, all related ratings are deleted too.
	if err := addConstraintIfNotExists(
		"offering_ratings",
		"fk_offering_ratings_offering",
		`ALTER TABLE offering_ratings
		 ADD CONSTRAINT fk_offering_ratings_offering
		 FOREIGN KEY (offering_id) REFERENCES offerings(offering_id) ON DELETE CASCADE`,
	); err != nil {
		return err
	}

	// OfferingRating -> User relationship. Anonymous ratings keep user_id NULL.
	if err := addConstraintIfNotExists(
		"offering_ratings",
		"fk_offering_ratings_user",
		`ALTER TABLE offering_ratings
		 ADD CONSTRAINT fk_offering_ratings_user
		 FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE`,
	); err != nil {
		return err
	}

	if err := ensureOfferingRatingUniqueIndexes(); err != nil {
		return err
	}

	// OfferingTagVote -> Offering / User relationships, same as OfferingRating.
	// Anonymous tag votes keep user_id NULL.
	if err := addConstraintIfNotExists(
		"offering_tag_votes",
		"fk_offering_tag_votes_offering",
		`ALTER TABLE offering_tag_votes
		 ADD CONSTRAINT fk_offering_tag_votes_offering
		 FOREIGN KEY (offering_id) REFERENCES offerings(offering_id) ON DELETE CASCADE`,
	); err != nil {
		return err
	}
	if err := addConstraintIfNotExists(
		"offering_tag_votes",
		"fk_offering_tag_votes_user",
		`ALTER TABLE offering_tag_votes
		 ADD CONSTRAINT fk_offering_tag_votes_user
		 FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE`,
	); err != nil {
		return err
	}
	// One vote per person per tag per offering, enforced at the DB level
	// (see OfferingTagVoteRepository.ReplaceMyTags).
	if err := config.DB.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_offering_tag_votes_user_unique
		ON offering_tag_votes (offering_id, user_id, tag_key)
		WHERE user_id IS NOT NULL
	`).Error; err != nil {
		return fmt.Errorf("failed creating offering_tag_votes user unique index: %w", err)
	}
	if err := config.DB.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_offering_tag_votes_voter_unique
		ON offering_tag_votes (offering_id, voter_key, tag_key)
		WHERE voter_key <> ''
	`).Error; err != nil {
		return fmt.Errorf("failed creating offering_tag_votes voter_key unique index: %w", err)
	}

	if err := dropRatingImportTables(); err != nil {
		return err
	}
	if err := dropTimetableImportTables(); err != nil {
		return err
	}

	// All migrations completed successfully
	// Database schema is now ready for application use
	return nil
}

func ensureDefaultSiteSettings() error {
	sql := `
		INSERT INTO site_settings (settings_id, default_academic_year, default_term, updated_at)
		VALUES (1, EXTRACT(YEAR FROM CURRENT_DATE)::smallint, 'spring', CURRENT_TIMESTAMP)
		ON CONFLICT (settings_id) DO NOTHING
	`
	if err := config.DB.Exec(sql).Error; err != nil {
		return fmt.Errorf("failed ensuring default site settings: %w", err)
	}
	return nil
}

func dropRatingImportTables() error {
	sql := `
		DROP TABLE IF EXISTS rating_import_rows CASCADE;
		DROP TABLE IF EXISTS rating_import_batches CASCADE;
		DROP TABLE IF EXISTS subject_ratings CASCADE;
	`
	if err := config.DB.Exec(sql).Error; err != nil {
		return fmt.Errorf("failed dropping rating import tables: %w", err)
	}
	return nil
}

// dropTimetableImportTables removes the old draft/publish staging tables
// (CSV import now writes directly into subjects/offerings/meetings — see
// OfferingRepository.ReplaceForScope — so there's no draft to stage).
func dropTimetableImportTables() error {
	sql := `
		DROP TABLE IF EXISTS timetable_import_rows CASCADE;
		DROP TABLE IF EXISTS timetable_import_batches CASCADE;
	`
	if err := config.DB.Exec(sql).Error; err != nil {
		return fmt.Errorf("failed dropping timetable import tables: %w", err)
	}
	return nil
}

func syncUICategories() error {
	sql := `
		DO $$
		BEGIN
			CREATE TEMP TABLE desired_categories (
				slug text PRIMARY KEY,
				name text NOT NULL,
				sort_order integer NOT NULL
			) ON COMMIT DROP;

				INSERT INTO desired_categories (slug, name, sort_order) VALUES
					('general-education', '総合教養科目（般教）', 1),
					('first-year-education', '初年次教育科目（初ゼミ）', 2),
					('foundation-list', '基礎教育科目', 3),
					('information-literacy', '情報リテラシー科目', 4),
					('english-japanese', '外国語科目(英語必修)-日本語教師', 5),
					('english-native', '外国語科目(英語必修)-英語教師', 6),
					('modern-system', '現代システム科学域', 7),
					('science', '理学部', 8),
					('engineering', '工学部', 9),
					('agriculture', '農学部', 10),
					('veterinary', '獣医学部', 11),
					('medicine', '医学部医学科', 12),
					('medical-rehab', '医学部リハビリテーション学科', 13),
					('nursing', '看護学部', 14),
					('human-life', '生活科学部', 15),
					('literature', '文学部', 16),
					('law', '法学部', 17),
					('economics', '経済学部', 18),
					('commerce', '商学部', 19),
					('chinese', '第二外国語（中国語）', 20),
					('korean', '第二外国語（朝鮮語）', 21),
					('russian', '第二外国語（ロシア語）', 22),
					('german', '第二外国語（ドイツ語）', 23),
					('french', '第二外国語（フランス語）', 24);

			CREATE TEMP TABLE legacy_category_slugs (
				old_slug text PRIMARY KEY,
				new_slug text NOT NULL
			) ON COMMIT DROP;

				INSERT INTO legacy_category_slugs (old_slug, new_slug) VALUES
					('mathematics', 'foundation-list'),
					('languages', 'english-japanese'),
					('arts', 'literature'),
					('general', 'general-education'),
					('foundation', 'foundation-list'),
					('first-year-seminar', 'first-year-education'),
					('english', 'english-native');

			INSERT INTO categories (slug, name, sort_order)
			SELECT d.slug, d.name, d.sort_order
			FROM desired_categories d
			WHERE NOT EXISTS (
				SELECT 1 FROM categories c WHERE c.slug = d.slug
			);

			UPDATE subjects s
			SET category_id = target.category_id
			FROM categories legacy
			JOIN legacy_category_slugs l ON l.old_slug = legacy.slug
			JOIN categories target ON target.slug = l.new_slug
			WHERE s.category_id = legacy.category_id;

				DELETE FROM categories c
				USING legacy_category_slugs l
				WHERE c.slug = l.old_slug;

				DELETE FROM categories c
				WHERE c.slug = 'specialized'
				  AND NOT EXISTS (
					SELECT 1 FROM subjects s WHERE s.category_id = c.category_id
				  );

			UPDATE categories c
			SET name = d.name,
				sort_order = d.sort_order
			FROM desired_categories d
			WHERE c.slug = d.slug;
		END $$;
	`
	if err := config.DB.Exec(sql).Error; err != nil {
		return fmt.Errorf("failed syncing UI categories: %w", err)
	}
	return nil
}

func renameLegacyAuthUIDColumn() error {
	sql := `
		DO $$
		BEGIN
			IF to_regclass('users') IS NOT NULL
				AND EXISTS (
					SELECT 1 FROM information_schema.columns
					WHERE table_schema = current_schema()
					  AND table_name = 'users'
					  AND column_name = 'firebase_uid'
				)
				AND NOT EXISTS (
					SELECT 1 FROM information_schema.columns
					WHERE table_schema = current_schema()
					  AND table_name = 'users'
					  AND column_name = 'auth_uid'
				)
			THEN
				ALTER TABLE users RENAME COLUMN firebase_uid TO auth_uid;
			END IF;
		END $$;
	`
	if err := config.DB.Exec(sql).Error; err != nil {
		return fmt.Errorf("failed renaming legacy users auth uid column: %w", err)
	}
	return nil
}

func migrateAdImagesTermTarget() error {
	sql := `
		DO $$
		BEGIN
			IF to_regclass('ad_images') IS NOT NULL THEN
				IF EXISTS (
					SELECT 1 FROM information_schema.columns
					WHERE table_schema = current_schema()
					  AND table_name = 'ad_images'
					  AND column_name = 'instrument_key'
				)
				AND NOT EXISTS (
					SELECT 1 FROM information_schema.columns
					WHERE table_schema = current_schema()
					  AND table_name = 'ad_images'
					  AND column_name = 'term'
				)
				THEN
					ALTER TABLE ad_images RENAME COLUMN instrument_key TO term;
				END IF;

				ALTER TABLE ad_images
					ADD COLUMN IF NOT EXISTS academic_year smallint NOT NULL DEFAULT (EXTRACT(YEAR FROM CURRENT_DATE)::smallint);

				ALTER TABLE ad_images
					ADD COLUMN IF NOT EXISTS term varchar(20) NOT NULL DEFAULT 'spring';

				UPDATE ad_images
				SET term = 'spring'
				WHERE term IS NULL
				   OR term NOT IN ('spring', 'fall');
			END IF;
		END $$;
	`
	if err := config.DB.Exec(sql).Error; err != nil {
		return fmt.Errorf("failed migrating ad_images term target: %w", err)
	}
	return nil
}

func ensureSemesterTermConstraints() error {
	updates := []struct {
		table  string
		column string
	}{
		{"offerings", "term"},
		{"timetables", "term"},
		{"ad_images", "term"},
		{"site_settings", "default_term"},
	}
	for _, update := range updates {
		sql := fmt.Sprintf(`
			UPDATE %s
			SET %s = 'spring'
			WHERE %s IS NULL OR %s NOT IN ('spring', 'fall')
		`, update.table, update.column, update.column, update.column)
		if err := config.DB.Exec(sql).Error; err != nil {
			return fmt.Errorf("failed normalizing %s.%s: %w", update.table, update.column, err)
		}
	}

	constraints := []struct {
		table string
		name  string
		ddl   string
	}{
		{"offerings", "chk_offerings_term_semester", `ALTER TABLE offerings ADD CONSTRAINT chk_offerings_term_semester CHECK (term IN ('spring', 'fall'))`},
		{"timetables", "chk_timetables_term_semester", `ALTER TABLE timetables ADD CONSTRAINT chk_timetables_term_semester CHECK (term IN ('spring', 'fall'))`},
		{"ad_images", "chk_ad_images_term_semester", `ALTER TABLE ad_images ADD CONSTRAINT chk_ad_images_term_semester CHECK (term IN ('spring', 'fall'))`},
		{"site_settings", "chk_site_settings_default_term_semester", `ALTER TABLE site_settings ADD CONSTRAINT chk_site_settings_default_term_semester CHECK (default_term IN ('spring', 'fall'))`},
	}
	for _, constraint := range constraints {
		if err := addConstraintIfNotExists(constraint.table, constraint.name, constraint.ddl); err != nil {
			return err
		}
	}
	return nil
}

func addConstraintIfNotExists(tableName, constraintName, ddl string) error {
	var exists bool
	check := `
		SELECT EXISTS (
			SELECT 1
			FROM pg_constraint c
			JOIN pg_class t ON t.oid = c.conrelid
			JOIN pg_namespace n ON n.oid = t.relnamespace
			WHERE c.conname = ?
			  AND t.relname = ?
			  AND n.nspname = current_schema()
		)
	`
	if err := config.DB.Raw(check, constraintName, tableName).Scan(&exists).Error; err != nil {
		return fmt.Errorf("failed checking constraint %s on %s: %w", constraintName, tableName, err)
	}
	if exists {
		return nil
	}
	if err := config.DB.Exec(ddl).Error; err != nil {
		return fmt.Errorf("failed creating constraint %s on %s: %w", constraintName, tableName, err)
	}
	return nil
}

// ensureOfferingRatingUniqueIndexes makes the "one vote per person per
// offering" rule a DB-level guarantee instead of just an application-level
// check-then-write (see OfferingRatingRepository.SaveRating). Without this,
// two concurrent requests from the same voter can both pass the "no existing
// row" check before either commits, landing two rows for the same voter —
// letting someone bypass the per-voter dedup entirely by firing requests in
// parallel. A partial unique index (scoped to rows that actually carry a
// voter identity) closes that race at the database level; SaveRating's
// upsert (ON CONFLICT) then relies on it.
//
// Existing duplicate rows (if any predate this index, e.g. from the race
// above) are collapsed first, keeping the most recently updated row per
// voter/offering, since CREATE UNIQUE INDEX fails outright on a table that
// already violates the constraint.
func ensureOfferingRatingUniqueIndexes() error {
	dedupeSQL := `
		DELETE FROM offering_ratings
		WHERE offering_rating_id IN (
			SELECT offering_rating_id FROM (
				SELECT offering_rating_id,
					ROW_NUMBER() OVER (
						PARTITION BY offering_id, %s
						ORDER BY updated_at DESC, offering_rating_id DESC
					) AS rn
				FROM offering_ratings
				WHERE %s
			) ranked
			WHERE ranked.rn > 1
		)
	`
	if err := config.DB.Exec(fmt.Sprintf(dedupeSQL, "user_id", "user_id IS NOT NULL")).Error; err != nil {
		return fmt.Errorf("failed deduping offering_ratings by user_id: %w", err)
	}
	if err := config.DB.Exec(fmt.Sprintf(dedupeSQL, "voter_key", "voter_key <> ''")).Error; err != nil {
		return fmt.Errorf("failed deduping offering_ratings by voter_key: %w", err)
	}

	if err := config.DB.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_offering_ratings_user_unique
		ON offering_ratings (offering_id, user_id)
		WHERE user_id IS NOT NULL
	`).Error; err != nil {
		return fmt.Errorf("failed creating offering_ratings user unique index: %w", err)
	}
	if err := config.DB.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_offering_ratings_voter_unique
		ON offering_ratings (offering_id, voter_key)
		WHERE voter_key <> ''
	`).Error; err != nil {
		return fmt.Errorf("failed creating offering_ratings voter_key unique index: %w", err)
	}
	return nil
}
