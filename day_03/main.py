def part1(grid):
    row = len(grid)
    col = len(grid[0])

    trees = {(r, c) for r in range(row) for c in range(col) if grid[r][c] == "#"}

    count = 0

    for r1, c1 in trees:
        for r2, c2 in trees:
            if r1 == r2 and c2 > c1:
                side = c2 - c1

                p3 = (r1 + side, c1)
                p4 = (r2 + side, c2)

                if p3 in trees and p4 in trees:
                    count += 1

    return count


def part2(grid):
    trees = {
        (r, c)
        for r, row in enumerate(grid)
        for c, cell in enumerate(row)
        if cell == "#"
    }

    count = 0

    for x1, y1 in trees:
        for x2, y2 in trees:
            if x2 <= x1 or y2 < y1:
                continue

            dx = x2 - x1
            dy = y2 - y1

            p3 = (x1 - dy, y1 + dx)
            p4 = (x2 - dy, y2 + dx)

            if p3 in trees and p4 in trees:
                count += 1

    return count


if __name__ == "__main__":
    with open("input.txt", "r") as f:
        grid = [line.strip() for line in f if line.strip()]

    print(part1(grid))
    print(part2(grid))
