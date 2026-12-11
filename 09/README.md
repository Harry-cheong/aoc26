# Advent Of Code Day 9: Peaceful Parlor

## Part 1

**Status: Solved**

**Approach: Greedy**

- We can think of each tile in terms of constraints for (top, right, bottom, left), where `-1` is undecided, `0` is unconnected and `1` is connected. For example, 

```
'|' {1, 0, 1, 0}
'-' {0, 1, 0, 1}
'F' {0, 1, 1, 0}
'7' {0, 0, 1, 1}
'L' {1, 1, 0, 0}
'J' {1, 0, 0, 1}
```

- We can initialise a grid of constraints for given tiles, top/bottom row and first/last col.

- For tiles that are yet to be set, we can use the constraints of neighbouring cells in the grid to find the likely tile as long as we have 2 out of the 4 side constraints. 

- We can do this iteratively until no further tiles can be set.