#include "trees/boosted_trees.hpp"

#include <LightGBM/c_api.h>

#include <stdexcept>

namespace intelligence::trees {

namespace {

constexpr int rounds = 150;

void stayQuiet() {
  static const int isSet = LGBM_RegisterLogCallback([](const char*) {});
  static_cast<void>(isSet);
}

void check(int code) {
  if (code != 0) {
    throw std::runtime_error(std::string("LightGBM: ") + LGBM_GetLastError());
  }
}

struct CloseDataset {
  void operator()(void* dataset) const { LGBM_DatasetFree(dataset); }
};

}

void Table::add(const std::vector<float>& row, bool label) {
  columns = static_cast<int>(row.size());
  values.insert(values.end(), row.begin(), row.end());
  labels.push_back(label ? 1.0F : 0.0F);
}

void BoostedTrees::Close::operator()(void* booster) const {
  LGBM_BoosterFree(booster);
}

BoostedTrees BoostedTrees::train(const Table& table, const std::string& categoryColumns, unsigned threads) {
  stayQuiet();
  if (table.rows() == 0) {
    throw std::invalid_argument("trees need examples");
  }
  const std::string shared = "verbose=-1 num_threads=" + std::to_string(threads) + " deterministic=true force_row_wise=true seed=1";
  const std::string dataParameters = shared + " max_bin=127 min_data_in_bin=3 categorical_feature=" + categoryColumns;
  DatasetHandle created = nullptr;
  check(LGBM_DatasetCreateFromMat(table.values.data(), C_API_DTYPE_FLOAT32, table.rows(), table.columns, 1, dataParameters.c_str(), nullptr, &created));
  const std::unique_ptr<void, CloseDataset> dataset(created);
  check(LGBM_DatasetSetField(dataset.get(), "label", table.labels.data(), table.rows(), C_API_DTYPE_FLOAT32));

  const std::string parameters = shared + " objective=binary learning_rate=0.05 num_leaves=15 min_data_in_leaf=20 feature_fraction=0.8 lambda_l2=5 cat_smooth=20 cat_l2=20 min_data_per_group=20";
  BoosterHandle booster = nullptr;
  check(LGBM_BoosterCreate(dataset.get(), parameters.c_str(), &booster));
  BoostedTrees trees(booster);
  for (int round = 0; round < rounds; ++round) {
    int isFinished = 0;
    check(LGBM_BoosterUpdateOneIter(booster, &isFinished));
    if (isFinished != 0) {
      break;
    }
  }
  return load(trees.save());
}

BoostedTrees BoostedTrees::load(const std::string& content) {
  stayQuiet();
  BoosterHandle booster = nullptr;
  int iterations = 0;
  check(LGBM_BoosterLoadModelFromString(content.c_str(), &iterations, &booster));
  return BoostedTrees(booster);
}

std::string BoostedTrees::save() const {
  std::int64_t size = 0;
  check(LGBM_BoosterSaveModelToString(booster_.get(), 0, -1, C_API_FEATURE_IMPORTANCE_SPLIT, 0, &size, nullptr));
  std::string content(static_cast<std::size_t>(size), '\0');
  check(LGBM_BoosterSaveModelToString(booster_.get(), 0, -1, C_API_FEATURE_IMPORTANCE_SPLIT, size, &size, content.data()));
  content.resize(content.find('\0') == std::string::npos ? content.size() : content.find('\0'));
  return content;
}

double BoostedTrees::chanceOf(const std::vector<float>& row) const {
  double chance = 0;
  std::int64_t size = 0;
  check(LGBM_BoosterPredictForMatSingleRow(booster_.get(), row.data(), C_API_DTYPE_FLOAT32, static_cast<int>(row.size()), 1, C_API_PREDICT_NORMAL, 0, -1, "num_threads=1 verbose=-1", &size, &chance));
  return chance;
}

}
