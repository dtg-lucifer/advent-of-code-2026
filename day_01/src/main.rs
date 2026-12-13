use std::{collections::HashMap, fs};

fn main() {
    let input = fs::read_to_string("input.txt").unwrap();

    let list: Vec<i64> = input.lines().map(|x| x.trim().parse().unwrap()).collect();
    println!("{}", most_occuring(&list))
}

fn most_occuring(list: &[i64]) -> i64 {
    let mut counters = HashMap::new();

    for &value in list {
        *counters.entry(value).or_insert(0) += 1;
    }

    let mut entries: Vec<_> = counters.into_iter().collect();

    entries.sort_by(|a, b| a.1.cmp(&b.1));

    entries.iter().take(3).map(|(id, _)| id).product()
}
