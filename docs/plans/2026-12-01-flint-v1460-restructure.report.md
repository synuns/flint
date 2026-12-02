# superlite build report

projection: fixed forecast saved at lint 2026-11-30T09:23:10 (plan edited since)

                         Projected    Actual  Delta
wall-clock (min)               8.5       n/a  n/a
agent cost (USD, +rework)      0.87      0.00  -0.87 (-100%)
task-minutes                  17.0       0.0  -17.0 (-100%)
agents                          10         0  -10 (-100%)
cost split: agents $0.00, rework $0.00, coordinator n/a, total $0.00
concurrency: peak 0 at once (projected 5); critical path actual n/a; projected T1 > T2 > T3 > T8 > T10 (8.5 min)
model mix: n/a
quality: tests 30 passed, 0 failed; first-time pass n/a; rework dispatches 0; open incidents 0

task  model      pred  actual  delta             cost

takeaway: cost 100% under
