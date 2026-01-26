#!/bin/bash
mysql -h localhost -P 53306 -u root -p123456 testdb << 'SQL'
UPDATE tasks SET cycle_total = CASE 
    WHEN cycle_time_type = 'daily' THEN DATEDIFF(due_date, DATE(created_at)) + 1
    WHEN cycle_time_type = 'weekly' THEN FLOOR(DATEDIFF(due_date, DATE(created_at)) / 7) + 1
    WHEN cycle_time_type = 'monthly' THEN TIMESTAMPDIFF(MONTH, created_at, due_date) + 1
    WHEN cycle_time_type = 'yearly' THEN TIMESTAMPDIFF(YEAR, created_at, due_date) + 1
    ELSE 0
END
WHERE is_cycle_task = 1 AND cycle_total = 0 AND due_date IS NOT NULL;
SQL
