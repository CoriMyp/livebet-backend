import asyncio
from aiogram import Dispatcher
from apscheduler.schedulers.asyncio import AsyncIOScheduler
from apscheduler.triggers.cron import CronTrigger

from bot import menu, user, employee, delpairs, daily_checkup, logs, bets, statistic
from config import bot
from data.utils import daily_update_employees, daily_checkup_bets, check_bets_storage
from modules import handler_init

dp = Dispatcher()


async def main():
	scheduler = AsyncIOScheduler()

	scheduler.add_job(
		daily_update_employees,
        trigger=CronTrigger(hour=0, minute=0),
        name="daily_update"
    )

	scheduler.add_job(
        daily_checkup_bets,
        trigger=CronTrigger(hour=4, minute=30),
        name="daily_checkup"
    )
	scheduler.start()

	asyncio.create_task(check_bets_storage())
	asyncio.create_task(handler_init())

	dp.include_routers(
		menu.router,
		user.router,
		employee.router,
		delpairs.router,
		daily_checkup.router,
		logs.router,
		bets.router,
		statistic.router
	)

	await dp.start_polling(bot)

if __name__ == "__main__":
	print("Bot started! (tg_manager)")
	asyncio.run(main())

