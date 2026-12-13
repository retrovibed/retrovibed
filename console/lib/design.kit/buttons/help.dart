import 'package:material_ui/material_ui.dart';
import '../help.dart' as kit;

class HelpButton extends StatelessWidget {
  final VoidCallback? onPressed;
  final double? size;
  final Widget help;

  const HelpButton({super.key, required this.onPressed, this.size, this.help = kit.HelpScope.None});

  @override
  Widget build(BuildContext context) {
    return kit.Help(
      IconButton(
        onPressed: onPressed,
        icon: Icon(Icons.help_center_outlined, size: size),
      ),
      help,
    );
  }
}
