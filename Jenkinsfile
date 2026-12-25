def runWithMise(String command) {
    sh """#!/bin/bash
set -euo pipefail
eval "\$(~/.local/bin/mise activate bash)"
${command}
"""
}

pipeline {
    agent any

    environment {
        DEPLOY_HOST = 'docker'
    }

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

        stage('Deploy API') {
            steps {
                runWithMise 'task deploy:api'
            }
        }

        stage('Migrate') {
            steps {
                runWithMise 'task deploy:migrate'
            }
        }

        stage('Seed') {
            when {
                expression { env.SEED_DEMO == 'true' }
            }
            steps {
                runWithMise 'task deploy:seed'
            }
        }
    }
}
