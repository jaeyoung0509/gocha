# Gocha Project Roadmap (Trae Agent Implementation)

This roadmap outlines the plan to incorporate "Trae Agent" concepts into the `gocha` project, focusing on a modular pipeline: **Generation → Pruning → Selection**.

## v0.1: Foundation & Architecture Design
- [ ] **Define Modular Interfaces**
    - [ ] Define `Planner` interface (High-level reasoning & task breakdown).
    - [ ] Define `Coder` interface (Patch generation).
    - [ ] Define `Pruner` interface (Filtering candidates).
    - [ ] Define `Selector` interface (Final decision making).
- [ ] **Setup Project Structure**
    - [ ] Create directory structure for agents/components.
    - [ ] Set up configuration for multi-model support (e.g., Gemini, Claude, GPT).

## v0.2: Patch Generation (Coder Agent)
- [ ] **Implement Coder Agent**
    - [ ] Support multiple LLM backends.
    - [ ] Implement diverse prompting strategies (minimal fix, refactor, etc.).
- [ ] **Ensemble Generation**
    - [ ] Mechanism to generate multiple candidate patches in parallel.

## v0.3: Patch Pruning (Pruner Agent)
- [ ] **Deduplication Logic**
    - [ ] Implement AST or diff-based similarity checks to group identical patches.
- [ ] **Regression Testing Integration**
    - [ ] Implement a test runner to validate patches against existing tests.
    - [ ] Filter out patches that fail compilation or tests immediately.

## v0.4: Patch Selection (Selector Agent)
- [ ] **Static Review Capability**
    - [ ] Implement logic to analyze diffs and code semantics.
- [ ] **Dynamic Verification**
    - [ ] Analyze execution logs and test results.
- [ ] **Decision Mechanism**
    - [ ] Implement majority voting or scoring system to select the best patch.

## v0.5: Full Pipeline Integration & Optimization
- [ ] **Pipeline Orchestration**
    - [ ] Connect Coder → Pruner → Selector into a seamless flow.
- [ ] **Performance Tuning**
    - [ ] Optimize parallel execution and resource usage.
- [ ] **CLI & Tools**
    - [ ] Update `gocha` CLI to run this new pipeline.
    - [ ] Add logging/trajectory recording for debugging.
