# LeetCode 218: The Skyline Problem | Sweep Line Algorithm + Max Heap | Go Solution

## Problem Description

You are given an array of buildings where each building is represented as:

`[left, right, height]`

Each building has:
- `left`: The x-coordinate of the left edge.
- `right`: The x-coordinate of the right edge.
- `height`: The height of the building.

The skyline is the outer contour formed by all buildings when viewed from a distance.

Return the skyline as a list of key points `[x, y]`, sorted by x-coordinate.

A key point represents a change in the skyline's height.

## Example 1

**Input:**

```text
buildings = [[2,9,10],[3,7,15],[5,12,12],[15,20,10],[19,24,8]]
