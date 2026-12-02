# superlite build report

projection: fixed forecast saved at lint 2026-12-02T14:23:57 (plan edited since)

                         Projected    Actual  Delta
wall-clock (min)              15.8       n/a  n/a
agent cost (USD, +rework)      1.32      0.00  -1.32 (-100%)
task-minutes                  40.1       0.0  -40.1 (-100%)
agents                          14         0  -14 (-100%)
cost split: agents $0.00, rework $0.00, coordinator n/a, total $0.00
concurrency: peak 0 at once (projected 6); critical path actual n/a; projected T1 > T3 > T10 > T12 > T14 (15.8 min)
model mix: n/a
quality: tests 30 passed, 0 failed; first-time pass n/a; rework dispatches 0; open incidents 0

task  model      pred  actual  delta             cost

takeaway: cost 100% under
