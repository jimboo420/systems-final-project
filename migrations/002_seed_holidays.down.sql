-- Migration 002: Rollback seed initial holiday data

DELETE FROM holidays
WHERE year = 2026
  AND (day, date, month, day_of_month, occasion) IN (
    ('Thursday', 'January 1', 1, 1, 'New Year''s Day'),
    ('Thursday', 'January 15', 1, 15, 'George Price Day'),
    ('Monday', 'March 9', 3, 9, 'National Heroes and Benefactor Day'),
    ('Friday', 'April 3', 4, 3, 'Good Friday'),
    ('Saturday', 'April 4', 4, 4, 'Holy Saturday'),
    ('Monday', 'April 6', 4, 6, 'Easter Monday'),
    ('Friday', 'May 1', 5, 1, 'Labour Day'),
    ('Saturday', 'August 1', 8, 1, 'Emancipation Day'),
    ('Thursday', 'September 10', 9, 10, 'St. George''s Caye Day'),
    ('Monday', 'September 21', 9, 21, 'Independence Day'),
    ('Monday', 'October 12', 10, 12, 'Indigenous People''s Resistance Day'),
    ('Thursday', 'November 19', 11, 19, 'Garifuna Settlement Day'),
    ('Friday', 'December 25', 12, 25, 'Christmas Day'),
    ('Saturday', 'December 26', 12, 26, 'Boxing Day')
  );
