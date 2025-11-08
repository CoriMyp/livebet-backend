from modules import postgres, logger, handler


# init postgres db
db = postgres.PostgresDB.connect(
	host="***",
	port="5432",
	user="***",
	password="***",
	dbname="***",
	sslmode="disable"
)

# init logger
logger = logger.Logger()


# init handler
async def handler_init():
	from uvicorn import Config, Server
	config = Config(handler.app, host="0.0.0.0", port=7020)
	server = Server(config)
	await server.serve()
