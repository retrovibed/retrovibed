import 'package:material_ui/material_ui.dart';
import 'buttons.dart';
import 'help.scope.dart';

class HelpToggle extends StatelessWidget {
  const HelpToggle({super.key});

  @override
  Widget build(BuildContext context) {
    return buttons.Help(onPressed: () => HelpScope.of(context)?.toggle());
  }
}
