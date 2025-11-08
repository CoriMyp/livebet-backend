from aiogram import Bot
from aiogram.client.default import DefaultBotProperties
from aiogram.enums import ParseMode


MAIN_GROUP = 0
bot = Bot(
	token="***",
	default=DefaultBotProperties(parse_mode=ParseMode.MARKDOWN_V2)
)
