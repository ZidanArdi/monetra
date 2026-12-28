import 'package:flutter/material.dart';

class MonetraTheme {
  MonetraTheme._();

  static const Color background = Color(0xFF0B0F17);
  static const Color surface = Color(0xFF121826);
  static const Color border = Color(0xFF1F2937);
  static const Color accent = Color(0xFF10B981);
  static const Color textPrimary = Color(0xFFF9FAFB);
  static const Color textSecondary = Color(0xFF9CA3AF);

  static ThemeData get dark {
    const colorScheme = ColorScheme.dark(
      primary: accent,
      onPrimary: Color(0xFF052E16),
      surface: surface,
      onSurface: textPrimary,
      outline: border,
    );

    return ThemeData(
      useMaterial3: true,
      brightness: Brightness.dark,
      colorScheme: colorScheme,
      scaffoldBackgroundColor: background,
      appBarTheme: const AppBarTheme(
        backgroundColor: background,
        foregroundColor: textPrimary,
        elevation: 0,
        centerTitle: false,
      ),
      cardTheme: CardThemeData(
        color: surface,
        elevation: 0,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(16),
          side: const BorderSide(color: border),
        ),
      ),
    );
  }
}
