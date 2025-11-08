from aiogram import Router, F, types
from aiogram.fsm.context import FSMContext
from data import keyboards, states
from datetime import datetime as dt
from modules import db, logger

router = Router()


@router.message(F.text == "Логи")
async def logs(message: types.Message, state: FSMContext):
	current_employee = db.get_employee(message.from_user.id)
	if not current_employee.is_admin:
		return

	await state.set_state(states.Logs.waiting_date)
	await message.answer(
		"Введи дату за которую хочешь посмотреть логи в формате DD-MM-YYYY",
		reply_markup=keyboards.cancel_logs_keyboard(),
		parse_mode="None"
	)


@router.message(states.Logs.waiting_date)
async def waiting_date(message: types.Message, state: FSMContext):
	date = message.text.strip()

	try:
		dt.strptime(date, "%d-%m-%Y")
	except ValueError:
		await message.answer("Неверный формат даты")
		return

	logger.log_action(message.from_user.id, f"Пользователь {message.from_user.first_name} просматривает логи за {date}")

	file_path = logger.get_main_logs_by_date(date)

	if file_path:
		await message.answer_document(
			document=types.FSInputFile(file_path)
		)
	else:
		await message.answer("Логи за эту дату не найдены")

	await state.clear()


@router.callback_query(F.data == "cancel_logs")
async def cancel_logs(callback: types.CallbackQuery, state: FSMContext):
	await state.clear()
	await callback.message.delete()
