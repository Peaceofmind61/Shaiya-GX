package vulkan

import vk "github.com/bbredesen/go-vk"

// go-vk opens "libvulkan.so" by default, a symlink that only development
// packages install. The loader's runtime name is always present.
func init() { vk.OverrideDefaultVulkanLibrary("libvulkan.so.1") }
