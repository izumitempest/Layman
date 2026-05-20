import re

def format_dvn(text):
    lines = text.split('\n')
    formatted_lines = []
    indent_level = 0
    indent_string = "    "
    
    # regexes to match Layman block structures
    opens_block = re.compile(r'\b(then|keep going while|for every number from|to\s+[a-zA-Z_]|attempt|check)\b')
    closes_block = re.compile(r'\b(end)\b')
    mid_block = re.compile(r'\b(else|on error|if it is\s+.*then)\b')
    
    for line in lines:
        stripped = line.strip()
        
        if not stripped:
            formatted_lines.append("")
            continue
            
        # Check if line starts with something that decreases indent
        if closes_block.match(stripped) or mid_block.match(stripped):
            indent_level = max(0, indent_level - 1)
            
        formatted_lines.append((indent_string * indent_level) + stripped)
        
        # Check if line ends with or contains something that increases indent
        if opens_block.search(stripped) or mid_block.match(stripped):
            indent_level += 1
            
    return '\n'.join(formatted_lines)
