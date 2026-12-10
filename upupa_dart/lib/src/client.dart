// upupa_dart/lib/src/client.dart
import 'dart:convert';
import 'package:http/http.dart' as http;
import 'auth_store.dart';
import 'services/auth_service.dart';
import 'services/collection_service.dart';
import 'services/realtime_service.dart';
import 'services/record_service.dart';
import 'services/storage_service.dart';

class UpupaClient {
  final String baseUrl;
  final AuthStore authStore;
  final http.Client _httpClient;

  late final AuthService auth;
  late final CollectionService collections;
  late final RecordService records;
  late final StorageService storage;
  late final RealtimeService realtime;

  UpupaClient(this.baseUrl, {AuthStore? authStore, http.Client? httpClient})
    : authStore = authStore ?? AuthStore(),
      _httpClient = httpClient ?? http.Client() {
    auth = AuthService(this);
    collections = CollectionService(this);
    records = RecordService(this);
    storage = StorageService(this);
    realtime = RealtimeService(this);
  }

  Map<String, String> buildHeaders({Map<String, String>? customHeaders}) {
    final headers = <String, String>{
      'Content-Type': 'application/json',
      ...?customHeaders,
    };

    if (authStore.isValid && authStore.token != null) {
      headers['Authorization'] = 'Bearer ${authStore.token}';
    }

    return headers;
  }

  Future<http.Response> sendGet(
    String path, {
    Map<String, String>? headers,
  }) async {
    final url = Uri.parse('$baseUrl$path');
    return await _httpClient.get(
      url,
      headers: buildHeaders(customHeaders: headers),
    );
  }

  Future<http.Response> sendPost(
    String path, {
    Object? body,
    Map<String, String>? headers,
  }) async {
    final url = Uri.parse('$baseUrl$path');
    return await _httpClient.post(
      url,
      headers: buildHeaders(customHeaders: headers),
      body: body != null ? jsonEncode(body) : null,
    );
  }

  Future<http.Response> sendPatch(
    String path, {
    Object? body,
    Map<String, String>? headers,
  }) async {
    final url = Uri.parse('$baseUrl$path');
    return await _httpClient.patch(
      url,
      headers: buildHeaders(customHeaders: headers),
      body: body != null ? jsonEncode(body) : null,
    );
  }

  Future<http.Response> sendDelete(
    String path, {
    Map<String, String>? headers,
  }) async {
    final url = Uri.parse('$baseUrl$path');
    return await _httpClient.delete(
      url,
      headers: buildHeaders(customHeaders: headers),
    );
  }

  Future<http.StreamedResponse> sendStreamed(http.BaseRequest request) async {
    return await _httpClient.send(request);
  }

  void dispose() {
    _httpClient.close();
  }
}
