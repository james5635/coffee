pipeline {
    agent any

    stages {
        stage('Deploy') {
            steps {
                sh '''#!/bin/bash
set -euo pipefail

curl -fsSL https://mise.run | sh
echo 'eval "$(~/.local/bin/mise activate)"' >> ~/.bashrc
source ~/.bashrc
mise install
task install
task check
task test
task build
task deploy
'''
            }
        }
    }
}
