def runWithMise(String command) {
    sh """#!/bin/bash
set -euo pipefail
eval "\$(~/.local/bin/mise activate bash)"
${command}
"""
}

pipeline {
    agent any

    stages {
        stage('Setup') {
            steps {
                sh '''#!/bin/bash
set -euo pipefail
curl -fsSL https://mise.run | sh
echo 'eval "$(~/.local/bin/mise activate)"' >> ~/.bashrc
eval "$(~/.local/bin/mise activate bash)"
mise install
'''
            }
        }

        stage('Install') {
            steps {
                runWithMise 'task install'
            }
        }

        stage('Check') {
            steps {
                runWithMise 'task check'
            }
        }

        stage('Test') {
            steps {
                runWithMise 'task test'
            }
        }

        stage('Build') {
            steps {
                runWithMise 'task build'
            }
        }

        stage('Deploy') {
            steps {
                runWithMise 'task deploy'
            }
        }
    }
}
