export const codeExamples = {
  VARIABLES: `note: Variables read like everyday instructions.
set score to 10
keep pi as 3.14

set remainder to what remains from 10 divided by 3
set total to score times (pi plus 2)

if total is greater than 50 then
    say "We passed the threshold!"
otherwise
    say "Keep trying."
finish`,

  FUNCTIONS: `how to calculate_factorial with n
    if n is less than 2 then
        give back 1
    otherwise
        give back n times execute calculate_factorial with (n minus 1)
    finish
finish

set result to execute calculate_factorial with 5
say "The factorial of 5 is " plus result`,

  CONCURRENCY: `execute process_massive_data with payload in the background as worker_task

say "Main thread is NOT blocked. Doing other things..."

wait for worker_task
say "Background job completed successfully!"`,

  WEB_REQUESTS: `set options to an object where method is "GET"
fetch from "https://api.github.com/users/layman" with options into response

if response's status is equal to 200 then
    set data to json parsed from response's body
    say "User found: " plus data's login
finish`,

  ERROR_HANDLING: `verify that "Math additions are correct"
    set x to 10
    set y to 20
    ensure (x plus y) is equal to 30
end

attempt
    set bad_data to json parsed from "malformed_text_string"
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
  COMPARE_LAYMAN: `set options to an object where method is "GET"
fetch from "https://api.github.com/users/layman" with options into response

if response's status is equal to 200 then
    set data to json parsed from response's body
    say "User found: " plus data's login
finish`
};
