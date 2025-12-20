class CreateDownloads < ActiveRecord::Migration[8.1]
  def change
    create_table :downloads do |t|
      t.integer :platform, null: false
      t.string :version, null: false
      t.string :ip_hash, limit: 16

      t.datetime :created_at, null: false

      t.index :created_at
      t.index :platform
    end
  end
end
