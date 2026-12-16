# superlite build report

projection: fixed forecast saved at lint 2026-12-15T15:46:30 (plan edited since)

                         Projected    Actual  Delta
wall-clock (min)               5.5       n/a  n/a
agent cost (USD, +rework)      0.95      0.00  -0.95 (-100%)
task-minutes                  17.9       0.0  -17.9 (-100%)
agents                          10         0  -10 (-100%)
cost split: agents $0.00, rework $0.00, coordinator n/a, total $0.00
concurrency: peak 0 at once (projected 7); critical path actual n/a; projected T7 > T8 > T9 (5.5 min)
model mix: n/a
quality: tests 32 passed, 0 failed; first-time pass n/a; rework dispatches 0; open incidents 39

task  model      pred  actual  delta             cost

takeaway: cost 100% under
