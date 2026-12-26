#pragma once

#include <filesystem>

namespace intelligence::system {

std::filesystem::path homeFolder();
bool isOnBattery();
bool isBusy();
void useLowPriority();
unsigned trainingThreads();

}
