const vscode = require('vscode');
const { LanguageClient } = require('vscode-languageclient/node');
const fs = require('fs');
const path = require('path');

let client;

function activate(context) {
    let command = 'layman';
    const localBinPath = '/home/izumi/.local/bin/layman';
    if (fs.existsSync(localBinPath)) {
        command = localBinPath;
    } else {
        // Fall back to checking workspace root
        const workspaceFolders = vscode.workspace.workspaceFolders;
        if (workspaceFolders && workspaceFolders.length > 0) {
            const workspaceBin = path.join(workspaceFolders[0].uri.fsPath, 'layman');
            if (fs.existsSync(workspaceBin)) {
                command = workspaceBin;
            }
        }
    }

    // 1. Spawning native 'layman' Go LSP compiler executable over Stdin/Stdout
    const serverOptions = {
        command: command,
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
