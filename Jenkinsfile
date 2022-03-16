pipeline {
  agent any
  options { timestamps () }

  stages {
    stage("git clone") {
      steps {
        git url: "https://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@github.com/reappay/bcapi.git",
            branch: "master",
            credentialsId: "rs-ops-alm-gitlab-devops_rc"
      }
    }

    stage("docker build"){
      steps {
        sh '''
          docker build -t rs-voting-bcapi -f ./Dockerfile .
	        docker tag rs-voting-bcapi:latest 086849521175.dkr.ecr.ap-northeast-2.amazonaws.com/rs-voting-bcapi:latest
        '''
      }
    }

    stage("docker ecr login"){
      steps {
        withCredentials([aws(credentialsId: 'rs-ops-aws-seoul-devops', accessKeyVariable: 'AWS_ACCESS_KEY_ID', secretKeyVariable: 'AWS_SECRET_ACCESS_KEY')]) {
          sh '''
            docker run --rm --name aws \
        		  -e AWS_ACCESS_KEY_ID="${AWS_ACCESS_KEY_ID}" \
		          -e AWS_SECRET_ACCESS_KEY="${AWS_SECRET_ACCESS_KEY}" \
		          -e AWS_DEFAULT_REGION="${AWS_DEFAULT_REGION}" \
		          -v "${PWD}:/aws" \
		          amazon/aws-cli ecr get-login-password --region ap-northeast-2 | docker login --username AWS --password-stdin 086849521175.dkr.ecr.ap-northeast-2.amazonaws.com
          '''
        }
      }
    }

    stage("docker aws push bcapi"){
      steps {
        sh '''
          docker push 086849521175.dkr.ecr.ap-northeast-2.amazonaws.com/rs-voting-bcapi:latest
        '''
      }
    }

    stage('docker prune') {
      steps {
        build job: 'rs-ops-docker-prune'
      }
    }

    stage("docker run bcapi"){
      environment {
        HOSTNAME = "bcapi"
        PORT = 8081
      }
      steps {
        withCredentials([aws(credentialsId: 'rs-ops-aws-seoul-devops', accessKeyVariable: 'AWS_ACCESS_KEY_ID', secretKeyVariable: 'AWS_SECRET_ACCESS_KEY')]) {
          sshagent(credentials: ['rs-voting-dev-ssh']) {
            sh """
              scp -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null ./run.sh ubuntu@${HOSTNAME}.voting.reappay.net:/home/ubuntu/
              ssh -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null ubuntu@${HOSTNAME}.voting.reappay.net bash -c '''
                chmod -R 755 /home/ubuntu/run.sh
              '''
              ssh -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null ubuntu@${HOSTNAME}.voting.reappay.net bash -c '''
                /home/ubuntu/run.sh -a "${AWS_ACCOUNT_ID}" -k "${AWS_ACCESS_KEY_ID}" -s "${AWS_SECRET_ACCESS_KEY}" -r "${AWS_DEFAULT_REGION}"  -i rs-voting-bcapi-${HOSTNAME} -p ${PORT}
              '''
            """
          }
        }
      }
    }
  }

 /*post{
   always{
      deleteDir()
   }
 }*/
}
