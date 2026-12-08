# Advent Of Code Day 8: Word Pass

## Part 1

**Status: Solved**

**Approach: Brute Force**

## Part 2

**Status: Solved**

**Approach: Math, Brute Force**

Part 2 introduces an offset of +100000000000000 to "Password Start". Part 1's Brute Force Approach of repeatedly extending the string until it reaches the start of the password is no longer viable. Do we really need the entire seed?

1. Using the formula $n(n+1)/2$, where n is the number of steps required, we can form an inequality $n(n+1)/2 > start + length - len(seed)$ and find the minimum number of steps, n required to reach start of the password.
2. We can then find the offset of the password within the extension in step n.
3. Find the seed until the length reaches n*2. With the offset, we can reverse the right segment of the seed to find our answer.