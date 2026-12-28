import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'router/app_router.dart';
import 'theme/monetra_theme.dart';

class MonetraApp extends ConsumerWidget {
  const MonetraApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final router = ref.watch(appRouterProvider);

    return MaterialApp.router(
      title: 'MONETRA',
      debugShowCheckedModeBanner: false,
      theme: MonetraTheme.dark,
      routerConfig: router,
    );
  }
}
