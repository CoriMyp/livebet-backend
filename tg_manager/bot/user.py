from aiogram import Router, F, types

from data import messages
from modules import db, logger


router = Router()


@router.callback_query(F.data.startswith("accept_user_") | F.data.startswith("block_user_"))
async def accept_block_user(callback: types.CallbackQuery):
	splitted = callback.data.split("_")
	action = splitted[0]

	user_id = int(splitted[-1])
	waiting_user = db.get_waiting_user(user_id)

	if action == "accept":
		employee = db.add_employee(user_id, waiting_user.name)
		waiting_user.remove()

		await callback.answer(f"Пользователь {waiting_user.name} принят")
		logger.log_action(user_id, f"Принял пользователя {waiting_user.name}")
		await messages.menu(None, employee)

	elif action == "block":
		waiting_user.block()

		await callback.answer(f"Пользователь {waiting_user.name} заблокирован")
		logger.log_action(user_id, f"Заблокировал пользователя {waiting_user.name}")
		await messages.admin_blocked_you(waiting_user)

	await callback.message.delete()
