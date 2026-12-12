# Advent Of Code Day 11: Sprawling Warehouse

## Part 1

**Status: Solved**

**Approach: String**

## Part 2

**Status: Unsolved**

**Approach: ?**

### ❌ Attempt 1

**Approach: 0/1 Knapsack**

- We start from the end of the instructions since we are given that the end result is 2026. There are two types of instructions    

1. Instructions with a condition. We can calculate acc before the instruction; if that fulfills the condition, we can add that to our subset of possibilities. If the acc value is unchanged by the condition, it is also a possible acc value before the instruction.

2. Instructions without a condition. Calculate acc before the instruction

- We can repeat that process until the very start of the instructions

- Approach works on smaller test case. However, checking every subset takes \(O(2^n)\) time, which blows up fast. Requires DP optimisation.