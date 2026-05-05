-- Migration 002: Seed initial holiday data

INSERT INTO holidays (day, date, month, day_of_month, year, occasion, created_at, updated_at)
VALUES
  ('Thursday', 'January 1', 1, 1, 2026, 'New Year''s Day', NOW(), NOW()),
  ('Thursday', 'January 15', 1, 15, 2026, 'George Price Day', NOW(), NOW()),
  ('Monday', 'March 9', 3, 9, 2026, 'National Heroes and Benefactor Day', NOW(), NOW()),
  ('Friday', 'April 3', 4, 3, 2026, 'Good Friday', NOW(), NOW()),
  ('Saturday', 'April 4', 4, 4, 2026, 'Holy Saturday', NOW(), NOW()),
  ('Monday', 'April 6', 4, 6, 2026, 'Easter Monday', NOW(), NOW()),
  ('Friday', 'May 1', 5, 1, 2026, 'Labour Day', NOW(), NOW()),
  ('Saturday', 'August 1', 8, 1, 2026, 'Emancipation Day', NOW(), NOW()),
  ('Thursday', 'September 10', 9, 10, 2026, 'St. George''s Caye Day', NOW(), NOW()),
  ('Monday', 'September 21', 9, 21, 2026, 'Independence Day', NOW(), NOW()),
  ('Monday', 'October 12', 10, 12, 2026, 'Indigenous People''s Resistance Day', NOW(), NOW()),
  ('Thursday', 'November 19', 11, 19, 2026, 'Garifuna Settlement Day', NOW(), NOW()),
  ('Friday', 'December 25', 12, 25, 2026, 'Christmas Day', NOW(), NOW()),
  ('Saturday', 'December 26', 12, 26, 2026, 'Boxing Day', NOW(), NOW())
ON CONFLICT (year, month, day_of_month) DO NOTHING;
