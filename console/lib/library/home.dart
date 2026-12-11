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
  final media.FnMediaSearch apisearch;
  final media.FnUploadRequest apiupload;
  final media.FnDownloadSearch apidownloading;
  final TextEditingController? controller;
  final FocusNode? focus;
  final String highlighted;
  final ValueNotifier<media.MediaSearchState> search;

  const Home({
    super.key,
    this.apisearch = media.media.search,
    this.apiupload = media.media.upload,
    this.apidownloading = media.discovered.downloading,
    this.controller,
    this.focus,
    required this.highlighted,
    required this.search,
  });

  @override
  State<StatefulWidget> createState() => _HomeState();
}

class _HomeState extends State<Home> with ds.LoadingState {
  final ValueNotifier<Future<List<media.Download>>> _downloading = ValueNotifier(Future.value(const []));
  final ValueNotifier<media.SearchMode> _mode = ValueNotifier(media.SearchMode.library);

  void _switchToMode(media.SearchMode m) {
    _mode.value = m;
    widget.focus?.requestFocus();
  }

  @override
  void dispose() {
    _mode.dispose();
    _downloading.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return downloads.DownloadingScope(
      downloading: _downloading,
      child: ValueListenableBuilder<media.SearchMode>(
        valueListenable: _mode,
        builder: (context, mode, _) => switch (mode) {
          media.SearchMode.library => Search(
            apisearch: widget.apisearch,
            apiupload: widget.apiupload,
            apidownloading: widget.apidownloading,
            controller: widget.controller,
            focus: widget.focus,
            highlighted: widget.highlighted,
            search: widget.search,
            mode: _mode,
            onModeChanged: _switchToMode,
          ),
          media.SearchMode.discovery => disc.Search(
            apiupload: widget.apiupload,
            apidownloading: widget.apidownloading,
            controller: widget.controller,
            focus: widget.focus,
            search: widget.search,
            mode: _mode,
            onModeChanged: _switchToMode,
          ),
          media.SearchMode.filesystem => filesystem.FilesystemBrowser(
            search: widget.search,
            apiupload: widget.apiupload,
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
