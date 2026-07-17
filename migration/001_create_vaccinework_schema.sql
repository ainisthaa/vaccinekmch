CREATE TABLE `Patient` (
  `patient_id` integer PRIMARY KEY AUTO_INCREMENT,
  `document_type` enum('id_card','passport') NOT NULL,
  `id_card` varchar(13) UNIQUE,
  `passport_id` varchar(50) UNIQUE,
  `line_id` varchar(100),
  `patient_type` enum('employee','student','company_employee','external') NOT NULL,
  `sex` enum('male','female') NOT NULL,
  `prefix` enum('นาย','นาง','นางสาว') NOT NULL,
  `first_name` varchar(100) NOT NULL,
  `last_name` varchar(100) NOT NULL,
  `tel_no` varchar(20) NOT NULL,
  `email` varchar(255),
  `underlying_disease` text,
  `age` integer,
  `address` text,
  `zip_code` varchar(9),
  `created_at` timestamp NOT NULL DEFAULT (now()),
  `created_by` varchar(100) NOT NULL,
  `updated_at` timestamp NULL,
  `updated_by` varchar(100),
  `deleted_at` timestamp NULL,
  `deleted_by` varchar(100)
);

CREATE TABLE `Screening_Record` (
  `record_id` integer PRIMARY KEY AUTO_INCREMENT,
  `patient_id` integer NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT (now()),
  `created_by` varchar(100) NOT NULL,
  `updated_at` timestamp NULL,
  `updated_by` varchar(100),
  `deleted_at` timestamp NULL,
  `deleted_by` varchar(100)
);

CREATE TABLE `Screening_Question` (
  `question_id` integer PRIMARY KEY AUTO_INCREMENT,
  `question_text` text NOT NULL,
  `is_active` boolean NOT NULL DEFAULT true,
  `display_order` integer NOT NULL DEFAULT 0,
  `created_at` timestamp NOT NULL DEFAULT (now()),
  `created_by` varchar(100) NOT NULL,
  `updated_at` timestamp NULL,
  `updated_by` varchar(100),
  `deleted_at` timestamp NULL,
  `deleted_by` varchar(100)
);

CREATE TABLE `Screening_Answer` (
  `record_id` integer NOT NULL,
  `question_id` integer NOT NULL,
  `answer` boolean NOT NULL,
  `remark` text,
  `created_at` timestamp NOT NULL DEFAULT (now()),
  `created_by` varchar(100) NOT NULL,
  `updated_at` timestamp NULL,
  `updated_by` varchar(100),
  `deleted_at` timestamp NULL,
  `deleted_by` varchar(100),
  PRIMARY KEY (`record_id`, `question_id`)
);

CREATE TABLE `Vaccination_Record` (
  `vaccination_id` integer PRIMARY KEY AUTO_INCREMENT,
  `patient_id` integer NOT NULL,
  `lot_id` integer NOT NULL,
  `shot_date` timestamp NOT NULL DEFAULT (now()),
  `created_at` timestamp NOT NULL DEFAULT (now()),
  `created_by` varchar(100) NOT NULL,
  `updated_at` timestamp NULL,
  `updated_by` varchar(100),
  `deleted_at` timestamp NULL,
  `deleted_by` varchar(100)
);

CREATE TABLE `Vaccine` (
  `vaccine_id` integer PRIMARY KEY AUTO_INCREMENT,
  `vaccine_name` varchar(150) UNIQUE NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT (now()),
  `created_by` varchar(100) NOT NULL,
  `updated_at` timestamp NULL,
  `updated_by` varchar(100),
  `deleted_at` timestamp NULL,
  `deleted_by` varchar(100)
);

CREATE TABLE `Vaccine_Lot` (
  `lot_id` integer PRIMARY KEY AUTO_INCREMENT,
  `vaccine_id` integer NOT NULL,
  `lot_number` varchar(100) NOT NULL,
  `initial_quantity` integer NOT NULL,
  `remaining_quantity` integer NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT (now()),
  `created_by` varchar(100) NOT NULL,
  `updated_at` timestamp NULL,
  `updated_by` varchar(100),
  `deleted_at` timestamp NULL,
  `deleted_by` varchar(100)
);

CREATE TABLE `Employee` (
  `employee_id` varchar(20) PRIMARY KEY,
  `patient_id` integer UNIQUE NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT (now()),
  `created_by` varchar(100) NOT NULL,
  `updated_at` timestamp NULL,
  `updated_by` varchar(100),
  `deleted_at` timestamp NULL,
  `deleted_by` varchar(100)
);

CREATE TABLE `Student` (
  `student_id` integer PRIMARY KEY,
  `patient_id` integer UNIQUE NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT (now()),
  `created_by` varchar(100) NOT NULL,
  `updated_at` timestamp NULL,
  `updated_by` varchar(100),
  `deleted_at` timestamp NULL,
  `deleted_by` varchar(100)
);

CREATE TABLE `Company_Employee` (
  `employee_id` varchar(20) PRIMARY KEY,
  `company_id` integer NOT NULL,
  `patient_id` integer UNIQUE NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT (now()),
  `created_by` varchar(100) NOT NULL,
  `updated_at` timestamp NULL,
  `updated_by` varchar(100),
  `deleted_at` timestamp NULL,
  `deleted_by` varchar(100)
);

CREATE TABLE `Company` (
  `company_id` integer PRIMARY KEY AUTO_INCREMENT,
  `company_name` varchar(255) UNIQUE NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT (now()),
  `created_by` varchar(100) NOT NULL,
  `updated_at` timestamp NULL,
  `updated_by` varchar(100),
  `deleted_at` timestamp NULL,
  `deleted_by` varchar(100)
);

CREATE TABLE `External_Person` (
  `external_id` integer PRIMARY KEY AUTO_INCREMENT,
  `patient_id` integer UNIQUE NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT (now()),
  `created_by` varchar(100) NOT NULL,
  `updated_at` timestamp NULL,
  `updated_by` varchar(100),
  `deleted_at` timestamp NULL,
  `deleted_by` varchar(100)
);

CREATE TABLE `System_Audit_Log` (
  `audit_id` integer PRIMARY KEY AUTO_INCREMENT,
  `table_name` varchar(100) NOT NULL,
  `record_id` integer NOT NULL,
  `action_type` varchar(20) NOT NULL,
  `old_values` text,
  `new_values` text,
  `changed_by` varchar(100) NOT NULL,
  `changed_at` timestamp NOT NULL DEFAULT (now())
);

ALTER TABLE `Screening_Record` ADD FOREIGN KEY (`patient_id`) REFERENCES `Patient` (`patient_id`);

ALTER TABLE `Vaccination_Record` ADD FOREIGN KEY (`patient_id`) REFERENCES `Patient` (`patient_id`);

ALTER TABLE `Screening_Answer` ADD FOREIGN KEY (`record_id`) REFERENCES `Screening_Record` (`record_id`) ON DELETE CASCADE;

ALTER TABLE `Screening_Answer` ADD FOREIGN KEY (`question_id`) REFERENCES `Screening_Question` (`question_id`);

ALTER TABLE `Vaccine_Lot` ADD FOREIGN KEY (`vaccine_id`) REFERENCES `Vaccine` (`vaccine_id`);

ALTER TABLE `Vaccination_Record` ADD FOREIGN KEY (`lot_id`) REFERENCES `Vaccine_Lot` (`lot_id`);

ALTER TABLE `Employee` ADD FOREIGN KEY (`patient_id`) REFERENCES `Patient` (`patient_id`);

ALTER TABLE `Student` ADD FOREIGN KEY (`patient_id`) REFERENCES `Patient` (`patient_id`);

ALTER TABLE `Company_Employee` ADD FOREIGN KEY (`patient_id`) REFERENCES `Patient` (`patient_id`);

ALTER TABLE `External_Person` ADD FOREIGN KEY (`patient_id`) REFERENCES `Patient` (`patient_id`);

ALTER TABLE `Company_Employee` ADD FOREIGN KEY (`company_id`) REFERENCES `Company` (`company_id`);
