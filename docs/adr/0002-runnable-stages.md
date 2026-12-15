# Preserve each runnable stage on a branch / 每个可运行阶段保留一个分支

Each stage builds on its predecessor in a linear Git history and includes its own code, instructions and tests. Early stages can simulate components on macOS and Linux so learners can observe the whole system before real components require Linux. Keeping a branch per stage makes each change easy to compare, at the cost of maintaining earlier lessons separately.

各阶段在同一条 Git 历史上依次演进，每个阶段都包含完整代码、说明和测试。前期在 macOS 和 Linux 上用模拟组件展示系统全貌，后期在 Linux 上接入真实组件。每个阶段保留一个分支，方便对比相邻阶段的变化，代价是旧课程需要单独维护。
