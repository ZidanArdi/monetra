/// Runtime configuration contract for the MONETRA mobile client.
///
/// Pass `--dart-define=API_BASE_URL=https://...` at build time to target
/// non-default environments. Mobile never connects directly to PostgreSQL,
/// Redis, or the internal Python AI service.
class AppConfig {
  AppConfig._();

  static const String apiBaseUrl = String.fromEnvironment(
    'API_BASE_URL',
    defaultValue: 'http://10.0.2.2:8080',
  );
}
