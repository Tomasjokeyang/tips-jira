#!/bin/bash
# 修复任务 ID 4 的 cycle_total

# 创建日期: 2026-01-28
# 截止日期: 2026-02-28
# 周期类型: daily
# 正确的总次数: 31 天 (1/28 - 2/28 包含两端)

mysql -h localhost -P 53306 -u root -pMyRoot123! testdb -e "UPDATE tasks SET cycle_total = 31 WHERE id = 4;"

echo "Updated cycle_total for task 4 to 31"
