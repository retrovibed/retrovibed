import 'package:material_ui/material_ui.dart';
import '../help.dart';

class SearchButton extends StatelessWidget {
  final VoidCallback? onPressed;
  final double? size;
  final Widget help;

  const SearchButton({super.key, required this.onPressed, this.size, this.help = HelpScope.None});

  @override
  Widget build(BuildContext context) {
    return Help(
      IconButton(
        onPressed: onPressed,
        icon: Icon(Icons.search_rounded, size: size),
      ),
      help,
    );
  }
}
