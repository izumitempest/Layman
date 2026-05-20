import sys
from lexer import Lexer
from parser_dvn import Parser
from interpreter import Interpreter

def run(text, interpreter):
    try:
        lexer = Lexer(text)
        tokens = lexer.tokenize()
        
        # print("Tokens:", tokens) # Debug
        
        parser = Parser(tokens)
        ast = parser.parse()
        
        # print("AST:", ast) # Debug
        
        return interpreter.interpret(ast)
    except Exception as e:
        print(f"Error: {e}")

def repl():
    print("DVN REPL - Type 'exit' to quit.")
    interpreter = Interpreter()
    while True:
        try:
            text = input("dvn> ")
            if text.strip() == "exit":
                break
            if not text.strip():
                continue
            run(text, interpreter)
        except (KeyboardInterrupt, EOFError):
            print("\nExiting.")
            break

def run_file(filename):
    interpreter = Interpreter()
    try:
        with open(filename, 'r') as f:
            text = f.read()
        run(text, interpreter)
    except FileNotFoundError:
        print(f"Error: File '{filename}' not found.")

def install_package(package_spec):
    import urllib.request
    import os
    
    spec = package_spec.replace("github.com/", "").replace("https://github.com/", "")
    parts = spec.strip("/").split("/")
    if len(parts) < 2:
        print(f"Error: Invalid package spec '{package_spec}'. Expected format: 'username/repo'")
        return
        
    username, repo = parts[-2], parts[-1]
    
    urls = [
        f"https://raw.githubusercontent.com/{username}/{repo}/main/{repo}.dvn",
        f"https://raw.githubusercontent.com/{username}/{repo}/main/init.dvn",
        f"https://raw.githubusercontent.com/{username}/{repo}/master/{repo}.dvn",
        f"https://raw.githubusercontent.com/{username}/{repo}/master/init.dvn",
    ]
    
    print(f"📥 Fetching package '{username}/{repo}' from GitHub...")
    content = None
    success_url = None
    
    for url in urls:
        try:
            req = urllib.request.Request(url)
            req.add_header("User-Agent", "Mozilla/5.0 LaymanPackageManager/1.0")
            with urllib.request.urlopen(req) as res:
                content = res.read()
                success_url = url
                break
        except Exception:
            continue
            
    if content is None:
        print(f"❌ Error: Could not download package '{username}/{repo}'. Searched sources:\n" + "\n".join(f" - {u}" for u in urls))
        return
        
    os.makedirs("modules", exist_ok=True)
    target_path = os.path.join("modules", f"{repo}.dvn")
    
    try:
        with open(target_path, "wb") as f:
            f.write(content)
        print(f"💾 Saved module source to {target_path}")
        print(f"✅ Successfully installed '{repo}'!")
    except Exception as e:
        print(f"❌ Error saving module: {e}")

def main():
    if len(sys.argv) > 1:
        if sys.argv[1] == 'fmt' and len(sys.argv) > 2:
            from formatter import format_dvn
            filename = sys.argv[2]
            try:
                with open(filename, 'r') as f:
                    text = f.read()
                formatted = format_dvn(text)
                with open(filename, 'w') as f:
                    f.write(formatted)
                print(f"Formatted {filename}")
            except Exception as e:
                print(f"Error formatting file: {e}")
        elif sys.argv[1] == 'get' and len(sys.argv) > 2:
            install_package(sys.argv[2])
        else:
            run_file(sys.argv[1])
    else:
        repl()

if __name__ == "__main__":
    main()

