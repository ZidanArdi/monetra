import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:monetra/app/config/app_config.dart';
import 'package:monetra/app/monetra_app.dart';

void main() {
  test('AppConfig provides a configurable local default API base URL', () {
    expect(AppConfig.apiBaseUrl, isNotEmpty);
    expect(AppConfig.apiBaseUrl, startsWith('http'));
  });

  testWidgets('MONETRA shell renders title and status', (tester) async {
    await tester.pumpWidget(const ProviderScope(child: MonetraApp()));
    await tester.pumpAndSettle();

    expect(find.text('MONETRA'), findsOneWidget);
    expect(find.text('Personal Finance Intelligence'), findsOneWidget);
  });
}
