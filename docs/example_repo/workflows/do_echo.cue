package ias

workflows: "echos": {
	name: "Do echos"
	trigger: {
		type: "cron"
		config: schedule: "* * * * *"
	}
	graph: {
		entrypoint: "create_file"
		nodes: {
			"create_file": {
				type: "command"
				config: command: "echo 'Hello world'"
			}
		}
	}
}