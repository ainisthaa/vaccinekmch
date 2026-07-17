INSERT INTO `Company` (`company_name`, `created_by`) VALUES
  ('shimizu', 'system'),
  ('Ashikaku', 'system'),
  ('BASF', 'system');

INSERT INTO `Contact` (`contact_id`, `company_id`, `created_by`) VALUES
  (6901, (SELECT company_id FROM `Company` WHERE company_name = 'shimizu'), 'system'),
  (6902, (SELECT company_id FROM `Company` WHERE company_name = 'Ashikaku'), 'system'),
  (6903, (SELECT company_id FROM `Company` WHERE company_name = 'BASF'), 'system');
