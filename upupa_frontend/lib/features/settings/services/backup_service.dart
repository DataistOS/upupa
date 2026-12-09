// upupa_frontend/lib/features/settings/services/backup_service.dart
import 'dart:convert';
import 'dart:developer';
import 'dart:typed_data';
import 'package:file_picker/file_picker.dart';
import 'package:http/http.dart' as http;
import 'package:shared_preferences/shared_preferences.dart';

class BackupService {
  static const String _baseUrl = 'http://127.0.0.1:8090/api/v1';

  Future<String?> downloadBackup() async {
    try {
      final prefs = await SharedPreferences.getInstance();
      final token = prefs.getString('auth_token');

      final uri = Uri.parse('$_baseUrl/backup');
      final response = await http.get(
        uri,
        headers: {if (token != null) 'Authorization': 'Bearer $token'},
      );

      if (response.statusCode != 200) {
        throw Exception(
          'Failed to download backup: ${response.statusCode} ${response.body}',
        );
      }

      final Uint8List bytes = response.bodyBytes;
      final timestamp = DateTime.now()
          .toIso8601String()
          .replaceAll(':', '-')
          .split('.')
          .first;
      final defaultFileName = 'upupa_backup_$timestamp.db';

      final savedPath = await FilePicker.saveFile(
        dialogTitle: 'Save Database Backup',
        fileName: defaultFileName,
        bytes: bytes,
      );

      if (savedPath != null) {
        log('Backup saved successfully to $savedPath (${bytes.length} bytes)');
      } else {
        log('Backup save dialog cancelled by user.');
      }

      return savedPath;
    } catch (e) {
      log('Backup error: $e');
      rethrow;
    }
  }

  Future<void> restoreBackup({
    required Uint8List fileBytes,
    required String filename,
  }) async {
    try {
      final prefs = await SharedPreferences.getInstance();
      final token = prefs.getString('auth_token');

      final uri = Uri.parse('$_baseUrl/backup/restore');
      final request = http.MultipartRequest('POST', uri);

      if (token != null && token.isNotEmpty) {
        request.headers['Authorization'] = 'Bearer $token';
      }

      request.files.add(
        http.MultipartFile.fromBytes('file', fileBytes, filename: filename),
      );

      final streamedResponse = await request.send();
      final response = await http.Response.fromStream(streamedResponse);

      if (response.statusCode == 200) {
        log('Backup restored successfully: ${response.body}');
        return;
      }

      String detail = response.body;
      try {
        final decoded = json.decode(response.body);
        if (decoded is Map && decoded['error'] != null) {
          detail = decoded['error'].toString();
        }
      } catch (_) {}

      throw Exception(
        'Failed to restore backup (${response.statusCode}): $detail',
      );
    } catch (e) {
      log('Restore error: $e');
      rethrow;
    }
  }
}
