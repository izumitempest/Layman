export const codeExamples = {
  VARIABLES: `note: This is a comment.
let score be 10
keep pi as 3.14

let remainder be what remains from 10 divided by 3
let total be score times (pi plus 2)

if total is greater than 50 then
    say "We passed the threshold!"
else
    say "Keep trying."
end`,

  FUNCTIONS: `to calculate_factorial using n
    if n is less than 2 then
        return 1
    else
        return n times do calculate_factorial using (n minus 1)
    end
end

let result be do calculate_factorial using 5
say "The factorial of 5 is {result}"`,

  CONCURRENCY: `do process_massive_data using payload in the background as worker_task

say "Main thread is NOT blocked. Doing other things..."

wait for worker_task
say "Background job completed successfully!"`,

  WEB_REQUESTS: `let options be an object where method is "GET"
fetch from "https://api.github.com/users/layman" with options into response

if response's status is equal to 200 then
    let data be json parsed from response's body
    say "User found: " plus data's login
end`,

  ERROR_HANDLING: `verify that "Math additions are correct"
    let x be 10
    let y be 20
    ensure (x plus y) is equal to 30
end

attempt
    let bad_data be json parsed from "malformed_text_string"
on error as err
    say "We safely caught a crash: " plus err
end`,
  COMPARE_RUST: `use std::error::Error;
use reqwest::header::USER_AGENT;
use serde::Deserialize;

#[derive(Deserialize, Debug)]
struct User {
    login: String,
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn Error>> {
    let client = reqwest::Client::new();
    let res = client
        .get("https://api.github.com/users/layman")
        .header(USER_AGENT, "Rust-App")
        .send()
        .await?;

    if res.status() == 200 {
        let text = res.text().await?;
        let user: User = serde_json::from_str(&text)?;
        println!("User found: {}", user.login);
    } else {
        println!("Error: {}", res.status());
    }

    Ok(())
}`,
  COMPARE_LAYMAN: `let options be an object where method is "GET"
fetch from "https://api.github.com/users/layman" with options into response

if response's status is equal to 200 then
    let data be json parsed from response's body
    say "User found: " plus data's login
end`
};
