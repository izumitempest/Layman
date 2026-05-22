const vscode = require('vscode');
const { LanguageClient, TransportKind } = require('vscode-languageclient/node');
const fs = require('fs');
const path = require('path');

let client;

/**
 * Resolve path to the layman executable.
 * Priority: user setting → workspace ./layman → "layman" on PATH.
 */
function resolveLaymanCommand() {
    const config = vscode.workspace.getConfiguration('layman');
    const configured = config.get('languageServerPath', '').trim();
    if (configured && fs.existsSync(configured)) {
        return configured;
    }
    if (configured) {
        vscode.window.showWarningMessage(
            `layman.languageServerPath not found: ${configured}. Trying workspace ./layman or PATH.`
        );
    }

    const workspaceFolders = vscode.workspace.workspaceFolders;
    if (workspaceFolders && workspaceFolders.length > 0) {
        const workspaceBin = path.join(workspaceFolders[0].uri.fsPath, 'layman');
        if (fs.existsSync(workspaceBin)) {
            return workspaceBin;
        }
    }

    return 'layman';
}

function activate(context) {
    const command = resolveLaymanCommand();

    const serverOptions = {
        command,
        args: ['lsp'],
        transport: TransportKind.stdio,
    };

    const clientOptions = {
        documentSelector: [{ scheme: 'file', language: 'dvn' }],
        synchronize: {
            fileEvents: vscode.workspace.createFileSystemWatcher('**/*.dvn'),
        },
    };

    client = new LanguageClient(
        'laymanLanguageServer',
        'Layman Language Server',
        serverOptions,
        clientOptions
    );

    context.subscriptions.push(
        vscode.commands.registerCommand('layman.runCurrentFile', async () => {
            const editor = vscode.window.activeTextEditor;
            if (!editor || editor.document.languageId !== 'dvn') {
                vscode.window.showWarningMessage('Open a .dvn file first.');
                return;
            }
            const file = editor.document.uri.fsPath;
            const term = vscode.window.createTerminal('Layman Run');
            term.show();
            term.sendText(`${command} run "${file}"`);
        })
    );

    client.start().then(
        () => {
            vscode.window.setStatusBarMessage('$(check) Layman LSP ready', 5000);
        },
        (err) => {
            vscode.window.showErrorMessage(
                `Layman LSP failed to start (${command} lsp): ${err.message}`
            );
        }
    );
}

function deactivate() {
    if (!client) {
        return undefined;
    }
    return client.stop();
}

module.exports = {
    activate,
    deactivate,
};
