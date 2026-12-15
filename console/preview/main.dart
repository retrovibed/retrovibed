import 'package:flutter/material.dart';

import 'preview.registry.gen.dart';

void main() {
  runApp(const PreviewNativeApp());
}

class PreviewNativeApp extends StatelessWidget {
  const PreviewNativeApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      home: Scaffold(
        body: ListView.builder(
          itemCount: discovered.length,
          itemBuilder: (context, index) => discovered[index](),
        ),
      ),
    );
  }
}
