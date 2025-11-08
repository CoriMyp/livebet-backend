from aiogram import Router, F, types
from aiogram.fsm.context import FSMContext

from data import messages, states
from modules import logger, db


router = Router()


@router.callback_query(F.data.startswith("employee_"))
async def employee(callback: types.CallbackQuery):
	employee_id = int(callback.data.split("_")[-1])
	employee = db.get_employee(employee_id)

	logger.log_action(employee.user_id, f"Смотрит что можно сделать с сотрудником {employee.name}")

	await messages.employee_control(callback.message, employee)


@router.callback_query(F.data.startswith("change_"))
async def change_employee(callback: types.CallbackQuery, state: FSMContext):
	splitted = callback.data.split("_")
	action = splitted[1]

	employee_id = int(splitted[-1])
	employee = db.get_employee(employee_id)

	if action == "name":
		await state.set_data({
			"employee": employee,
			"callback": callback
		})
		await state.set_state(states.Employee.waiting_name)
		await messages.waiting_name(callback.message, employee)
		return

	elif action == "admin":
		employee.is_admin = not employee.is_admin
		logger.log_action(employee.user_id, f"Сменил статус админа у сотрудника {employee.name} на {employee.is_admin}")

	elif action == "bets":
		employee.can_manage_bets = not employee.can_manage_bets
		logger.log_action(employee.user_id, f"Сменил статус управления ставками у сотрудника {employee.name} на {employee.can_manage_bets}")

	elif action == "deletions":
		await messages.choose_deletions(callback.message, employee)
		return

	elif action == "delete":
		await messages.delete_employee_sure(callback.message, employee)
		return

	elif action == "done":
		await callback.message.delete()
		await messages.menu(None, employee)
		return

	await messages.employee_control(callback.message, employee)


@router.callback_query(F.data.startswith("delete_employee_"), F.data.startswith("block_employee_"))
async def delete_block_employee(callback: types.CallbackQuery):
	splitted = callback.data.split("_")
	action = splitted[0]

	employee_id = int(splitted[-1])
	employee = db.get_employee(employee_id)

	if action == "delete":
		employee.remove()

		await callback.answer(f"Сотрудник {employee.name} удален")
		await messages.employee_deleted(employee)

		logger.log_action(employee.user_id, f"Удалил сотрудника {employee.name}")

	elif action == "block":
		employee.block()

		await callback.answer(f"Сотрудник {employee.name} заблокирован")
		await messages.admin_blocked_you(employee)

		logger.log_action(employee.user_id, f"Заблокировал сотрудника {employee.name}")

	await callback.message.delete()


@router.callback_query(F.data.startswith("deletions_"))
async def deletions_change(callback: types.CallbackQuery):
	splitted = callback.data.split("_")
	action = splitted[1]

	employee_id = int(splitted[-1])
	employee = db.get_employee(employee_id)

	if action == "sub":
		amount = int(splitted[2])
		if employee.daily_deletions - amount < 0:
			return

		employee.daily_deletions -= amount

	elif action == "add":
		amount = int(splitted[2])
		employee.daily_deletions += amount

	elif action == "done":
		await messages.employee_control(callback.message, employee)
		logger.log_action(employee.user_id, f"Изменил кол-во удалений пар у сотрудника {employee.name} на {employee.daily_deletions}")
		return

	elif action == "current":
		return

	await messages.choose_deletions(callback.message, employee)


@router.message(states.Employee.waiting_name)
async def name_change(message: types.Message, state: FSMContext):
	data = await state.get_data()
	employee = data.get("employee")
	callback = data.get("callback")

	new_name = message.text.strip()

	employee.name = new_name
	await state.clear()

	await message.delete()
	await callback.answer(f"Новое имя сотрудника: {new_name}")
	await messages.employee_control(callback.message, employee)

	logger.log_action(employee.user_id, f"Изменил имя сотрудника {employee.name} на {new_name}")


@router.callback_query(F.data == "cancel_waiting_name", states.Employee.waiting_name)
async def cancel_waiting_name(callback: types.CallbackQuery, state: FSMContext):
	data = await state.get_data()
	await state.clear()

	employee = data.get("employee")

	await messages.employee_control(callback.message, employee)
