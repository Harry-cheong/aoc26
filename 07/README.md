# Advent Of Code Day 7: Lava Flows

## Part 1: SHOVEL

**Status: Solved**

**Approach: Brute Force**

Looking at the sample, we can categorise the instructions into 3 types

1. Exact Location
- e.g. A is at 10606,13707

2. Point Distance
- e.g. B is +17,-161 from A
- As long as one point is known, we can use the distance to find the other point

3. Between 2 Points
- e.g. SHOVEL is between F and C
- As long as 2 out of 3 points are known, we can determine the coordinate of the remaining point

An easy way to categorise it is by the number of parts after splitting the string. We can perform these operations until no further changes can be made. 

## Part 2: X

**Status: Unsolved**

**Approach: ?**

After performing part 1, 453 instructions are left. If we look at the instructions closely, instructions can actually be solved indirectly. A simple example to illustrate this is:

```
A is at (1, 1)
A is between B and C
B is (-2, 3) from C
```

A, B and C can be solved algebraically.

### ❌ Attempt 1

**Approach: Brute Force**

My first intuition is to find cases where the following conditions below are met

1. a "Between 2 Points" instruction and a "Point Distance" instruction share 2 points
2. the third point is known

However, no further progress is possible. Likely because the relationships between points can go further than 2 statements.

### ❌ Attempt 2

**Approach: Symbolic Substitution**

My second attempt takes it one step further.

1. Choose an unknown point and let is be "X"
2. Follow the instructions and find the coordinates of other points. Each point can be represented in a linear equation a*X + c. Repeat this process until no further equation can be written
3. If one point has a known coordinate, we can solve for X and find all other points.

However, no further progress is made. I believe one unknown may not be sufficient, instead we have to deal with multiple unknowns and a system of linear equations.
