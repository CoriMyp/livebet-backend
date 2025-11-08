import csv
import random as rd

from aiogram.types import Message, BufferedInputFile
from config import bot
from data import keyboards, utils
from datetime import datetime as dt, timedelta as td
from io import StringIO


async def wait_for_access(msg: Message):
	await msg.answer("Жди пока администратор даст доступ к боту\nИли заблокирует тебя :D")


async def menu(msg: Message | None, employee):
	if msg:
		await msg.answer(
			f"Привет, {employee.name}\n\n"
			"Выбери действие",
			reply_markup=keyboards.menu_keyboard(employee)
		)
	else:
		await bot.send_message(
			employee.user_id,
			f"Привет, {employee.name}\n\n"
			"Выбери действие",
			reply_markup=keyboards.menu_keyboard(employee)
		)


async def employees_list(msg: Message, employees):
	await msg.answer(
		"Сотрудники:\n"
		+ "\n".join([
			f"[{employee.name}](tg://user?id={employee.user_id})"
			for employee in employees
		]),
		reply_markup=keyboards.employees_keyboard(employees)
	)


async def waiting_users_list(admins, waiting_users):
	for admin in admins:
		[await bot.send_message(admin.user_id,
		                        f"Новый пользователь [{waiting_user.name}](tg://user?id={waiting_user.id})\n"
		                        "Принять или заблокировать?",
		                        reply_markup=keyboards.accept_block_user_keyboard(waiting_user.id)
		                        ) for waiting_user in waiting_users]


async def employee_control(msg: Message, employee):
	await msg.edit_text(
		f"**Управление {'админом' if employee.is_admin else 'сотрудником'}** [{employee.name}](tg://user?id={employee.user_id})\n\n",
		reply_markup=keyboards.employee_control_keyboard(employee)
	)


async def waiting_name(msg: Message, employee):
	await msg.edit_text(
		f"Введи новое имя для [{employee.name}](tg://user?id={employee.user_id})",
		reply_markup=keyboards.cancel_waiting_name_keyboard()
	)


async def choose_deletions(msg: Message, employee):
	await msg.edit_text(
		f"Выбери количество удалений лиг/команд для [{employee.name}](tg://user?id={employee.user_id})",
		reply_markup=keyboards.choose_deletions_keyboard(employee)
	)


async def delete_employee_sure(msg: Message, employee):
	await msg.edit_text(
		f"Уверен, что хочешь удалить/заблокировать сотрудника [{employee.name}](tg://user?id={employee.user_id})?",
		reply_markup=keyboards.delete_employee_keyboard(employee)
	)


async def admin_blocked_you(waiting_user):
	await bot.send_message(waiting_user.id,
	                       "Увы, администратор заблокировал тебя",
	                       reply_markup=keyboards.none_keyboard()
	                       )


async def employee_deleted(employee):
	await bot.send_message(employee.user_id,
	                       "Тебя удалили из списка пользователей\n"
	                       "Напиши /start, чтобы залогиниться снова",
	                       reply_markup=keyboards.none_keyboard()
	                       )


# DAILY CHECKUP BETS MESSAGES
good_morning_messages = [
	"Доброе утречко", "Доброе утро всем", "С добрым утром",
	"Доброе утро, коллеги", "Доброе утро, команда",
	"Всем доброго утречка", "Доброго утра", "С добрым утром всех"
]

async def send_good_morning(group_id: int):
	await bot.send_message(
		group_id,
		rd.choice(good_morning_messages)
	)

async def send_count_bets(group_id: int, count_all: int, count_not_completed: int):
	text = (
		f"из них {count_not_completed} ставок без результата\n\n"
		f"Проставьте пожалуйста результаты для них\n"
		"(после напишите /daily_checkup)" if count_not_completed else ""
	)
	await bot.send_message(
		group_id,
		f"За вчера проставлено {count_all} ставок\n"

		f"{text}",
		parse_mode=None
	)


async def send_not_completed_bets(group_id: int, bets):
	for bet in bets:
		await bot.send_message(
			group_id,
			f"Ставка `{bet.key_outcome}`\n"
			f"Исход: `{bet.correct_data['outcome']}`\n"
			f"ROI: `{bet.correct_data['roi']}`\n\n"

			f"Кэф {bet.correct_data['first']['bookmaker']}: `{bet.correct_data['first']['score']}`\n"
			f"Кэф {bet.correct_data['second']['bookmaker']}: `{bet.correct_data['second']['score']}`\n\n"

			f"Проставьте результат для ставки",
			reply_markup=keyboards.bet_results_keyboard(bet)
		)


async def send_daily_checkup(group_id: int, bets, sum_placed, sum_profit, sum_roi, salary, work_time):
	csv_buffer = StringIO()
	writer = csv.DictWriter(csv_buffer, fieldnames=[
		"key_outcome",
		"Match",
		"Outcome",
		"Coef",
		"ROI",
		"Placed",
		"Profit"
	])
	writer.writeheader()
	for bet in bets:
		row = {
			"key_outcome": bet.key_outcome,
			"Match": f"{bet.data['pair']['first']['homeName']} - {bet.data['pair']['first']['awayName']}",
			"Outcome": bet.correct_data["outcome"],
			"Coef": bet.data["coef"],
			"ROI": f"{bet.correct_data['roi']:.2f}",
			"Placed": bet.data["sum"],
			"Profit": bet.real_profit
		}
		writer.writerow(row)

	csv_binary = csv_buffer.getvalue().encode('utf-8')
	csv_buffer.close()

	yesterday = dt.now() - td(days=1)
	hours, minutes = int(work_time // 3600), int((work_time % 3600) // 60)

	await bot.send_document(
		chat_id=group_id,
		document=BufferedInputFile(
			csv_binary,
			filename=f"{yesterday.strftime('%Y-%m-%d')}.csv"
		),
		caption=f"За вчера проставлено {len(bets)} ставок\n\n"
		        f"Проставлено: `{sum_placed}`\n"
		        f"Профит: `{round(sum_profit)}`\n"
		        f"Сумарный ROI: `{sum_roi:.2f}`\n"
		        f"Зарплата: `{salary:.2f}`\n"
		        f"Рабочее время: {hours}h {minutes}m\n\n"
		        f"Подтвердите всё ли верно",
		reply_markup=keyboards.daily_checkup_confirm_keyboard()
	)


# LOG BET MESSAGES
async def send_bet(group_id: int, bet_id, pair):
	mode = "live" if pair.isLive else "prematch"

	first_bk, second_bk = pair.first.bookmaker, pair.second.bookmaker
	match_name = f"{pair.first.homeName} - {pair.first.awayName}"
	score = f"{int(pair.first.homeScore)}-{int(pair.first.awayScore)}"
	coef1, coef2 = pair.outcome.score1.value, pair.outcome.score2.value

	return await bot.send_message(
		chat_id=group_id,
		text=(
			f"{first_bk} \- {second_bk} \({mode}\)\n"
			f"Спорт: {pair.sportName}\n\n"

			f"Лига: `{pair.first.leagueName}`\n"
			f"Матч: `{match_name}`\n"
			f"Счёт: `{score}`\n\n"

			f"Исход: `{pair.outcome.outcome}`\n"
			f"ROI: `{pair.outcome.roi}`\n"
			f"{first_bk}: `{coef1}`\n"
			f"{second_bk}: `{coef2}`\n\n"

			"Введите данные или удалите ставку если она ложная"
		),
		reply_markup=keyboards.bet_keyboard(bet_id)
	)


async def edit_bet(message: Message, text, pair):
	mode = "live" if pair.isLive else "prematch"

	first_bk, second_bk = pair.first.bookmaker, pair.second.bookmaker
	match_name = f"{pair.first.homeName} - {pair.first.awayName}"
	score = f"{int(pair.first.homeScore)}-{int(pair.first.awayScore)}"
	coef1, coef2 = pair.outcome.score1.value, pair.outcome.score2.value

	await message.edit_text(
		text=(
			f"{first_bk} \- {second_bk} \({mode}\)\n"
			f"Спорт: {pair.sportName}\n\n"

			f"Лига: `{pair.first.leagueName}`\n"
			f"Матч: `{match_name}`\n"
			f"Счёт: `{score}`\n\n"

			f"Исход: `{pair.outcome.outcome}`\n"
			f"ROI: `{pair.outcome.roi}`\n"
			f"{first_bk}: `{coef1}`\n"
			f"{second_bk}: `{coef2}`\n\n"

			f"{utils.escape_md(text)}"
		),
		reply_markup=None
	)


# MISS BET
async def send_miss_bet(group_id: int, pair):
	mode = "live" if pair.isLive else "prematch"

	first_bk, second_bk = pair.first.bookmaker, pair.second.bookmaker
	match_name = f"{pair.first.homeName} - {pair.first.awayName}"
	score = f"{int(pair.first.homeScore)}-{int(pair.first.awayScore)}"
	coef1, coef2 = pair.outcome.score1.value, pair.outcome.score2.value

	await bot.send_message(
		group_id,
		text=(
			"❌ Пропущена хорошая ставка ❌\n\n"

			f"{first_bk} \- {second_bk} \({mode}\)\n"
			f"Спорт: {pair.sportName}\n\n"

			f"Лига: `{pair.first.leagueName}`\n"
			f"Матч: `{match_name}`\n"
			f"Счёт: `{score}`\n\n"

			f"Исход: `{pair.outcome.outcome}`\n"
			f"ROI: `{pair.outcome.roi}`\n"
			f"{first_bk}: `{coef1}`\n"
			f"{second_bk}: `{coef2}`\n\n"
		)
	)


# STATISTIC
async def send_statistic_filters(message: Message, bookmakers: list[str], sports: list[str]):
	return await message.answer(
		text="Выберите фильтры для статистики:\n\n"
		     "Тип:\n"
		     "Спорт:\n"
		     "Букмейкер:",
		reply_markup=keyboards.statistic_filters_keyboards(bookmakers, sports)
	)


async def update_statistic_filters(message: Message, bookmakers: list[str], sports: list[str],
                                   line: str="", sport: str="", bookmaker: str=""):
	await message.edit_text(
		text="Выберите фильтры для статистики:\n\n"
		     f"Тип: {line}\n"
		     f"Спорт: {sport}\n"
		     f"Букмейкер: {bookmaker}",
		reply_markup=keyboards.statistic_filters_keyboards(bookmakers, sports)
	)
