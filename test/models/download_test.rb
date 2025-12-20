require "test_helper"
require "ostruct"

class DownloadTest < ActiveSupport::TestCase
  setup do
    Download.delete_all
    Rails.cache.clear
  end

  test "valid download with all attributes" do
    download = Download.new(platform: :windows, version: "1.0.0", ip_hash: "abc123")
    assert download.valid?
  end

  test "requires platform" do
    download = Download.new(version: "1.0.0", ip_hash: "abc123")
    assert_not download.valid?
    assert_includes download.errors[:platform], "can't be blank"
  end

  test "requires version" do
    download = Download.new(platform: :windows, ip_hash: "abc123")
    assert_not download.valid?
    assert_includes download.errors[:version], "can't be blank"
  end

  test "platform enum values" do
    assert_equal 0, Download.platforms[:windows]
    assert_equal 1, Download.platforms[:macos]
    assert_equal 2, Download.platforms[:linux]
  end

  test "track! creates download with hashed IP" do
    request = OpenStruct.new(remote_ip: "192.168.1.1")

    download = Download.track!(platform: :macos, version: "2.0.0", request: request)

    assert download.persisted?
    assert_equal "macos", download.platform
    assert_equal "2.0.0", download.version
    assert_equal 16, download.ip_hash.length
    assert_equal Digest::SHA256.hexdigest("192.168.1.1")[0, 16], download.ip_hash
  end

  test "total_count returns count of all downloads" do
    3.times { |i| Download.create!(platform: :windows, version: "1.#{i}.0", ip_hash: "hash#{i}") }

    assert_equal 3, Download.total_count
  end

  test "total_count returns accurate count" do
    Download.create!(platform: :windows, version: "1.0.0", ip_hash: "hash1")
    assert_equal 1, Download.total_count

    Download.create!(platform: :linux, version: "1.0.0", ip_hash: "hash2")
    # Note: In production, this would be cached for 5 minutes
    # Test environment uses null_store, so it always returns fresh count
    assert_equal 2, Download.total_count
  end

  test "by_platform groups downloads by platform" do
    Download.create!(platform: :windows, version: "1.0.0", ip_hash: "hash1")
    Download.create!(platform: :windows, version: "1.1.0", ip_hash: "hash2")
    Download.create!(platform: :macos, version: "1.0.0", ip_hash: "hash3")
    Download.create!(platform: :linux, version: "1.0.0", ip_hash: "hash4")

    result = Download.by_platform

    assert_equal 2, result["windows"]
    assert_equal 1, result["macos"]
    assert_equal 1, result["linux"]
  end

  test "by_platform returns accurate grouping" do
    Download.create!(platform: :windows, version: "1.0.0", ip_hash: "hash1")
    result1 = Download.by_platform
    assert_equal 1, result1["windows"]

    Download.create!(platform: :windows, version: "1.1.0", ip_hash: "hash2")
    # Note: In production, this would be cached for 5 minutes
    # Test environment uses null_store, so it always returns fresh count
    result2 = Download.by_platform
    assert_equal 2, result2["windows"]
  end
end
