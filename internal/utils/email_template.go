package utils

import "fmt"

func GetOTPEmailTemplate(code string) string {
	return fmt.Sprintf(`
	<!DOCTYPE html>
	<html>
	<head>
		<style>
			.container { font-family: Arial, sans-serif; max-width: 600px; margin: auto; border: 1px solid #ddd; border-radius: 8px; padding: 20px; }
			.header { text-align: center; border-bottom: 1px solid #ddd; padding-bottom: 20px; }
			.content { padding: 20px; text-align: center; }
			.otp { font-size: 32px; font-weight: bold; letter-spacing: 5px; color: #1a73e8; margin: 20px 0; }
			.footer { font-size: 12px; color: #777; text-align: center; border-top: 1px solid #ddd; padding-top: 20px; }
		</style>
	</head>
	<body>
		<div class="container">
			<div class="header">
				<h2>Verifikasi Akun</h2>
			</div>
			<div class="content">
				<p>Halo,</p>
				<p>Gunakan kode OTP di bawah ini untuk menyelesaikan proses verifikasi Anda:</p>
				<div class="otp">%s</div>
				<p>Kode ini akan <b>kadaluarsa dalam 5 menit</b>.</p>
				<p>Jika Anda tidak merasa meminta kode ini, abaikan saja email ini.</p>
			</div>
			<div class="footer">
				<p>&copy; 2026 MyApps. All rights reserved.</p>
			</div>
		</div>
	</body>
	</html>
	`, code)
}
