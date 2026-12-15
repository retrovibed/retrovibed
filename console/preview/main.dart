import 'package:material_ui/material_ui.dart';
import 'preview.registry.gen.dart';
import 'package:retrovibed/themed.dart';

void main() {
  runApp(const PreviewNativeApp());
}

class PreviewNativeApp extends StatelessWidget {
  const PreviewNativeApp({super.key});

  @override
  Widget build(BuildContext context) {
    return Themed(
      Scaffold(
        body: ListView.builder(
          itemCount: discovered.length,
          itemBuilder: (context, index) => discovered[index](),
        ),
      ),
    );
  }
}
