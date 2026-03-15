package main

import (
	"bytes"
	"html/template"
	"sync"
)

type Recipient struct {
	Name  string
	Email string
}

func main() {
	recipientChannel := make(chan Recipient) // Start a goroutine to load recipients from the CSV file, channel to send Recipient structs to the main goroutine and by not defining size we mean that the channel is unbuffered, meaning that the sender will block until the receiver is ready to receive the data. This ensures that we can synchronize the loading of recipients with the processing of those recipients in the main goroutine and if we define the size we mean that the channel is buffered.

	//annonymous function to load recipients from the CSV file and send them to the channel, this allows us to run the loading process concurrently with the main goroutine that will process the recipients.
	go func() {
		loadRecipient("./emails.csv", recipientChannel)
	}()

	var wg sync.WaitGroup

	workerCount := 5

	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go emailWorker(1, recipientChannel, &wg)
	}

	wg.Wait()
}

func executeTemplate(r Recipient) (string, error) {
	t, err := template.ParseFiles("email.tmpl")
	if err != nil {
		return "", err
	}

	var tpl bytes.Buffer
	err = t.Execute(&tpl, r)
	if err != nil {
		return "", err
	}

	return tpl.String(), nil

}
