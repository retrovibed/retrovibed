import 'package:material_ui/material_ui.dart';
import '../help.dart';

class LinkButton extends StatelessWidget {
  final VoidCallback? onPressed;
  final double? size;
  final Widget help;

  const LinkButton({super.key, required this.onPressed, this.size, this.help = HelpScope.None});

  @override
  Widget build(BuildContext context) {
    return Help(
      IconButton(
        onPressed: onPressed,
        icon: Icon(Icons.link, size: size),
      ),
      help,
    );
  }
}
