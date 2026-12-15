# superlite build report

projection: fixed forecast saved at lint 2026-12-15T10:15:56 (plan edited since)

                         Projected    Actual  Delta
wall-clock (min)               6.3       n/a  n/a
agent cost (USD, +rework)      0.93      0.00  -0.93 (-100%)
task-minutes                  18.3       0.0  -18.3 (-100%)
agents                          10         0  -10 (-100%)
cost split: agents $0.00, rework $0.00, coordinator n/a, total $0.00
concurrency: peak 0 at once (projected 8); critical path actual n/a; projected T5 > T4 > T10 (6.3 min)
model mix: n/a
quality: tests 31 passed, 1 failed; first-time pass n/a; rework dispatches 0; open incidents 0

task  model      pred  actual  delta             cost

takeaway: cost 100% under
