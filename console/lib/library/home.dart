import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/discovery.dart' as disc;
import 'package:retrovibed/downloads.dart' as downloads;
import 'package:retrovibed/community/social.home.dart' as social;
import 'dropdown.nav.menu.dart';
import 'package:retrovibed/filesystem.dart' as filesystem;
import 'search.dart';

class Home extends StatefulWidget {
  static const EdgeInsets kMargin = const EdgeInsets.all(8.0);
  final EdgeInsets margin;
  final TextEditingController? controller;
  final FocusNode? focus;
  final String highlighted;
  final ValueNotifier<media.MediaSearchState> search;

  const Home({
    super.key,
    this.margin = kMargin,
    this.controller,
    this.focus,
    required this.highlighted,
    required this.search,
  });

  @override
  State<StatefulWidget> createState() => _HomeState();
}

class _HomeState extends State<Home> with ds.Stateful, ds.LoadingState {
  final ValueNotifier<media.SearchMode> _mode = ValueNotifier(media.SearchMode.library);

  void _switchToMode(media.SearchMode m) {
    _mode.value = m;
    widget.focus?.requestFocus();
  }

  @override
  void dispose() {
    _mode.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return ds.Container(
      margin: widget.margin,
      decoration: BoxDecoration(color: theme.colorScheme.surface),
      // decoration: BoxDecoration(color: theme.colorScheme.surface),
      ValueListenableBuilder<media.SearchMode>(
        valueListenable: _mode,
        builder: (context, mode, _) => switch (mode) {
          media.SearchMode.library => Search(
            controller: widget.controller,
            focus: widget.focus,
            highlighted: widget.highlighted,
            search: widget.search,
            mode: _mode,
            onModeChanged: _switchToMode,
          ),
          media.SearchMode.discovery => disc.Search(
            controller: widget.controller,
            focus: widget.focus,
            search: widget.search,
            mode: _mode,
            onModeChanged: _switchToMode,
          ),
          media.SearchMode.filesystem => filesystem.Browser(
            search: widget.search,
            controller: widget.controller,
            focus: widget.focus,
            mode: _mode,
            onModeChanged: _switchToMode,
          ),
          media.SearchMode.downloads => downloads.AutoHelp(
            downloads.MeteredWarning(
              downloads.Display(
                leading: [
                  ds.CompactingMenu.pinned(
                    DropdownNavMenu.options(
                      icon: const Icon(Icons.download),
                      search: widget.search,
                      mode: _mode,
                      onModeChanged: _switchToMode,
                    ),
                  ),
                ],
              ),
            ),
          ),
          media.SearchMode.social => social.SocialHome(
            search: widget.search,
            mode: _mode,
            onModeChanged: _switchToMode,
          ),
        },
      ),
    );
  }
}
