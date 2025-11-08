from aiogram import Router, F, types
from aiogram.filters import CommandStart
from aiogram.fsm.context import FSMContext

from data import messages, keyboards, states
from modules import db

router = Router()


@router.message(CommandStart(), F.chat.type == "private")
async def on_start(message: types.Message):
	if db.get_blocked_user(message.from_user.id):
		return

	employee = db.get_employee(message.from_user.id)

	if not employee:
		db.add_waiting_user(message.from_user.id, message.from_user.first_name)
		await messages.wait_for_access(message)
		return

	await messages.menu(message, employee)


@router.message(F.text == "Сотрудники", F.chat.type == "private")
async def employees(message: types.Message):
	current_employee = db.get_employee(message.from_user.id)
	if current_employee and not current_employee.is_admin:
		return

	employees = db.get_all_employees()

	await messages.employees_list(message, employees)


@router.message(F.text == "Ожидающие", F.chat.type == "private")
async def waiting_users(message: types.Message):
	current_employee = db.get_employee(message.from_user.id)
	if current_employee and not current_employee.is_admin:
		return

	admins = db.get_all_admins()
	waiting_users = db.get_all_waiting_users()

	if waiting_users:
		await messages.waiting_users_list(admins, waiting_users)
	else:
		await message.answer("Нет ожидающих пользователей")


@router.message(F.text == "Удалить пару", F.chat.type == "private")
async def delpairs(message: types.Message, state: FSMContext):
	current_employee = db.get_employee(message.from_user.id)
	if current_employee and not current_employee.daily_deletions:
		return

	await state.set_state(states.DelPairs.waiting_bookmaker1)

	bookmakers = db.get_bookmakers()

	await message.answer(
		"Букмекер1 - Букмекер2\n\n"
		"Выбери первого букмекера:",
		reply_markup=keyboards.delpairs_bookmaker_keyboard(bookmakers),
		parse_mode="None"
	)


@router.message(F.text == "Ссылки", F.chat.type == "private")
async def client_link(message: types.Message):
	employee = db.get_employee(message.from_user.id)
	if not employee:
		return

	await message.answer(
		f"[Ссылка на клиент](https://ibet.team/client?token={employee.token})\n"
		f"[Ссылка на runner](https://ibet.team/runner?token={employee.token})\n"
		f"[Ссылка на метчинг](https://ibet.team/leagues?token={employee.token})\n\n"
		f"[Ссылка на сотрудников](https://ibet.team/employees?token={employee.token})"
	)


@router.message(F.text == "Статистика", F.chat.type == "private")
async def statistic_menu(message: types.Message):
	current_employee = db.get_employee(message.from_user.id)
	if not current_employee and not current_employee.is_admin:
		return

	await message.answer(
		"Зднсь можно получить файл статистики по тестовым ставкам\n"
		"или статистику по live/prematch и спорту основных ставок",
		reply_markup=keyboards.statistic_menu_keyboard()
	)

