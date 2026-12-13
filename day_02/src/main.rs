use std::fs;

fn main() {
    let colors = "roygbv";
    let order = "rvbgyo";

    let program = fs::read_to_string("input.txt").unwrap();

    let program = program.trim();

    let mut counts = [0usize; 6];

    for instruction in program.chars() {
        let index = colors.find(instruction).unwrap();
        counts[index] += 1;
    }

    let mut current: i32 = 0;
    let mut total_distance: i64 = 0;

    for instruction in order.chars() {
        let target = colors.find(instruction).unwrap() as i32;
        let count = counts[target as usize];

        for _ in 0..count {
            let mut distance = (target - current + 6) % 6;

            if distance == 0 {
                distance = 6;
            }

            total_distance += distance as i64;
            current = target;
        }
    }

    println!("{}", total_distance);
}
