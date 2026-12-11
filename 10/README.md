# Advent Of Code Day 10: Icy Expense

## Part 1

**Status: Solved**

**Approach: BFS, Backtracking**

- We need to find the lowest total moves required for every robot to move to a shelter. Each shelter can only be taken up by one robot. 

- It is quite close to a classic grid pathfinding problem. However, there is the probability that two robots are equal distance from the same shelter. Since only robot can claim the shelter, we have to find the second closest shelter for both robots and see which one is closer. Therefore, a pure greedy approach will not work.

- My solution is to use BFS to work out the distance of each robot to all the shelters. Let's look at the first board,

```
###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################
```

```
map[{5 5}:8 {11 5}:-1 {17 5}:-1]
map[{5 5}:-1 {11 5}:8 {17 5}:-1]
map[{5 5}:-1 {11 5}:-1 {17 5}:12]
```

- Since the number of robots on the board is small, we can use a backtracking algorithm to try out every permutation of a robot claiming a shelter to find the minimum total moves.