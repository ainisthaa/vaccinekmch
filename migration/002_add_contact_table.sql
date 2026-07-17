CREATE TABLE `Contact` (
  `contact_id` integer PRIMARY KEY AUTO_INCREMENT,
  `company_id` integer NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT (now()),
  `created_by` varchar(100) NOT NULL,
  `updated_at` timestamp NULL,
  `updated_by` varchar(100),
  `deleted_at` timestamp NULL,
  `deleted_by` varchar(100)
);

ALTER TABLE `Contact` ADD FOREIGN KEY (`company_id`) REFERENCES `Company` (`company_id`);
