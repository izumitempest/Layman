const vscode = require('vscode');
const { LanguageClient } = require('vscode-languageclient/node');

let client;

function formatLayman(text) {
    const lines = text.split('\n');
    const formattedLines = [];
    let indentLevel = 0;
    const indentString = "    ";
    
    // Regex matching Layman block-opening and closing keywords
    const opensBlock = /\b(then|keep going while|for every number from|to\s+[a-zA-Z_]|attempt|check)\b/;
    const closesBlock = /\b(end)\b/;
    const midBlock = /\b(else|on error|if it is\s+.*then)\b/;
    
    for (let line of lines) {
        const stripped = line.trim();
        
        if (!stripped) {
            formattedLines.push("");
            continue;
        }
        
        if (closesBlock.test(stripped) || midBlock.test(stripped)) {
            indentLevel = Math.max(0, indentLevel - 1);
        }
        
        formattedLines.push((indentString.repeat(indentLevel)) + stripped);
        
        if (opensBlock.test(stripped) || midBlock.test(stripped)) {
            indentLevel += 1;
        }
    }
    return formattedLines.join('\n');
}

function activate(context) {
    // 1. Spawning native 'layman' Go LSP compiler executable over Stdin/Stdout
    const serverOptions = {
        command: 'layman',
        args: ['lsp']
    };

    // 2. Language client options, registering for Layman (.dvn) document scheme
    const clientOptions = {
        documentSelector: [{ scheme: 'file', language: 'dvn' }],
        synchronize: {
            fileEvents: vscode.workspace.createFileSystemWatcher('**/*.dvn')
        }
    };

    // 3. Instantiate and start vscode-languageclient
    client = new LanguageClient(
        'laymanLanguageServer',
        'Layman Language Server',
        serverOptions,
        clientOptions
    );

    client.start();

    // 4. Client-side formatting provider fallback
    const provider = vscode.languages.registerDocumentFormattingEditProvider('dvn', {
        provideDocumentFormattingEdits(document, options, token) {
            const lastLine = document.lineAt(document.lineCount - 1);
            const range = new vscode.Range(new vscode.Position(0, 0), lastLine.range.end);
            const formatted = formatLayman(document.getText());
            return [vscode.TextEdit.replace(range, formatted)];
        }
    });
    context.subscriptions.push(provider);
}

function deactivate() {
    if (!client) {
        return undefined;
    }
    return client.stop();
}

module.exports = {
    activate,
    deactivate
};
