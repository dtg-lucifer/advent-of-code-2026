use std::{collections::HashSet, fs};

type Point = (i32, i32);

fn part1(trees: &HashSet<Point>) -> usize {
    let mut counter = 0;

    for &(r1, c1) in trees {
        for &(r2, c2) in trees {
            if r1 == r2 && c2 > c1 {
                let side = c2 - c1;

                let p3 = (r1 + side, c1);
                let p4 = (r1 + side, c2);

                if trees.contains(&p3) && trees.contains(&p4) {
                    counter += 1;
                }
            }
        }
    }

    return counter;
}

fn part2(grid: &HashSet<Point>) -> i32 {
    let mut count = 0;

    for &(x1, y1) in grid {
        for &(x2, y2) in grid {
            if x2 > x1 && y2 >= y1 {
                let dx = x2 - x1;
                let dy = y2 - y1;

                let p3 = (x1 - dy, y1 + dx);
                let p4 = (x2 - dy, y2 + dx);

                if grid.contains(&p3) && grid.contains(&p4) {
                    count += 1;
                }
            }
        }
    }

    count
}

fn main() {
    // Read input
    let input = fs::read_to_string("input.txt").expect("Failed to read input.txt");

    // Build tree coordinate set
    let trees: HashSet<Point> = input
        .lines()
        .enumerate()
        .flat_map(|(r, line)| {
            line.trim()
                .chars()
                .enumerate()
                .filter(|(_, ch)| *ch == '#')
                .map(move |(c, _)| (r as i32, c as i32))
        })
        .collect();

    println!("Part 1: {}", part1(&trees));
    println!("Part 2: {}", part2(&trees));
}
