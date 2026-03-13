package infrastructure

type WoolworthsClient struct {
	supermarketClient SupermarketClient
}

func NewWoolworthsClient(settings SupermarketClientSettings) ISupermarketClient {
	client := &WoolworthsClient{
		supermarketClient: SupermarketClient{
			settings: settings,
			jobQueue: make(chan FakeApiContext, 100),
		},
	}

	client.supermarketClient.processJobs()
	return client
}

func (receiver *WoolworthsClient) QueueJob(fakeApiContext FakeApiContext) {
	receiver.supermarketClient.QueueJob(fakeApiContext)
}
